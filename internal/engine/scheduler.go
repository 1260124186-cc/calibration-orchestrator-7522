package engine

import (
	"example.com/calibration-orchestrator/internal/domain"
)

// RegisterDeviceInput 是登记设备时的入参。
type RegisterDeviceInput struct {
	Name       string
	Capability string
	Tags       []string
	Notes      string
}

// RegisterDevice 登记一台新设备，默认处于 ready 状态。
// 重名设备会被仓储拒绝并返回冲突错误。
func (e *Engine) RegisterDevice(in RegisterDeviceInput) (domain.Device, error) {
	normalized, err := domain.NewDeviceInput{
		Name:       in.Name,
		Capability: in.Capability,
		Tags:       in.Tags,
		Notes:      in.Notes,
	}.Validate()
	if err != nil {
		return domain.Device{}, err
	}
	if _, exists := e.store.Devices().FindByName(normalized.Name); exists {
		return domain.Device{}, domain.NewError(domain.CodeConflict, "device name already exists")
	}
	now := e.now()
	device := domain.Device{
		ID:         domain.NewID(domain.DeviceIDPrefix),
		Name:       normalized.Name,
		Capability: normalized.Capability,
		Tags:       normalized.Tags,
		Notes:      normalized.Notes,
		Status:     domain.DeviceReady,
		Registered: now,
		UpdatedAt:  now,
	}
	if err := e.store.Devices().Save(device); err != nil {
		return domain.Device{}, err
	}
	e.recordEvent(domain.EventDeviceRegistered, "", device.ID, "registered device "+device.Name)
	return device, nil
}

// ScheduleRunInput 是创建校准运行时的入参。
// 当 ProtocolName 为空时，引擎按 Capability 在目录中匹配协议模板。
type ScheduleRunInput struct {
	DeviceID     string
	ProtocolName string
	Operator     string
	Protocol     *domain.NewProtocolInput
}

// ScheduleRun 创建一条待开始的校准运行。
// 服务会校验设备处于可校准状态、协议不为空，并为运行生成阶段计划。
// 设备独占通过原子地把 ready 切换到 calibrating 抢占，确保并发调度下
// 同一台设备不会同时进入两个运行。
func (e *Engine) ScheduleRun(in ScheduleRunInput) (domain.CalibrationRun, error) {
	device, err := e.store.Devices().Get(in.DeviceID)
	if err != nil {
		return domain.CalibrationRun{}, err
	}
	// 协议解析与能力匹配是纯计算，先在锁外完成以减少临界区。
	protocol, err := e.resolveProtocol(in)
	if err != nil {
		return domain.CalibrationRun{}, err
	}
	if device.Capability != protocol.Capability {
		return domain.CalibrationRun{}, domain.NewError(domain.CodeValidation, "protocol capability does not match device")
	}
	now := e.now()
	// 原子地抢占设备：只有 ready 才能切换到 calibrating。
	maintenance, reserved := e.store.Devices().TryReserveForCalibration(device.ID, now)
	if !reserved {
		// 设备被限制/退役，或已被并发请求抢走——按维护结论返回错误。
		return domain.CalibrationRun{}, e.deviceBlockedError(device, maintenance)
	}
	// 已抢占设备后再做冗余的活跃运行检查，确保不会与历史数据冲突。
	if active := e.store.Runs().ActiveForDevice(device.ID); len(active) > 0 {
		// 既然已有活跃运行，说明抢占前设备不应处于 ready，回滚为 ready。
		_ = e.store.Devices().Apply(device.ID, func(d *domain.Device) error {
			d.Status = domain.DeviceReady
			d.UpdatedAt = now
			return nil
		})
		return domain.CalibrationRun{}, domain.NewError(domain.CodeRunAlreadyActive, "device already has an active run")
	}
	run := domain.CalibrationRun{
		ID:         domain.NewID(domain.RunIDPrefix),
		DeviceID:   device.ID,
		DeviceName: device.Name,
		Capability: device.Capability,
		Protocol:   protocol,
		Status:     domain.RunPlanned,
		Operator:   in.Operator,
		Created:    now,
		UpdatedAt:  now,
	}
	if err := e.store.Runs().Save(run); err != nil {
		// 保存失败时把设备回滚到 ready，避免悬挂占用。
		_ = e.store.Devices().Apply(device.ID, func(d *domain.Device) error {
			d.Status = domain.DeviceReady
			d.UpdatedAt = now
			return nil
		})
		return domain.CalibrationRun{}, err
	}
	e.recordEvent(domain.EventRunScheduled, run.ID, device.ID, "scheduled run for "+device.Name)
	return run, nil
}

// deviceBlockedError 将维护结论映射为对应的领域错误码。
func (e *Engine) deviceBlockedError(device domain.Device, m domain.MaintenanceState) error {
	switch device.Status {
	case domain.DeviceRetired:
		return domain.NewError(domain.CodeDeviceRetired, m.Reason)
	case domain.DeviceRestricted:
		return domain.NewError(domain.CodeDeviceRestricted, m.Reason)
	case domain.DeviceCalibrating:
		return domain.NewError(domain.CodeDeviceNotCalibratable, m.Reason)
	default:
		return domain.NewError(domain.CodeDeviceNotCalibratable, m.Reason)
	}
}

// resolveProtocol 解析运行所用协议，优先使用显式输入，其次按名称匹配目录。
// 既未指定协议也未指定模板名称时，返回空协议错误，由调用方提前传入协议。
func (e *Engine) resolveProtocol(in ScheduleRunInput) (domain.Protocol, error) {
	if in.Protocol != nil {
		return in.Protocol.Materialize()
	}
	if in.ProtocolName != "" {
		if proto, ok := e.catalog.Get(in.ProtocolName); ok {
			return proto, nil
		}
		return domain.Protocol{}, domain.NewError(domain.CodeValidation, "unknown protocol template")
	}
	return domain.Protocol{}, domain.ErrProtocolEmpty
}
