package domain

import (
	"sort"
	"strings"
	"time"
)

// DeviceStatus 表示设备在校准生命周期中的状态。
type DeviceStatus string

// 设备状态枚举，命名与规范一致。
const (
	DeviceReady       DeviceStatus = "ready"
	DeviceCalibrating DeviceStatus = "calibrating"
	DeviceRestricted  DeviceStatus = "restricted"
	DeviceRetired     DeviceStatus = "retired"
)

// CanCalibrate 判断设备当前是否可以创建新的校准运行。
// 只有处于 ready 状态的设备才能进入新的校准流程。
func (s DeviceStatus) CanCalibrate() bool {
	return s == DeviceReady
}

// MaintenanceState 汇总维护相关的可用性结论，供运行调度和复核使用。
type MaintenanceState struct {
	Status       DeviceStatus
	Reason       string
	BlockNewRuns bool
}

// Evaluate 根据状态得到维护结论。
func (s DeviceStatus) Evaluate() MaintenanceState {
	switch s {
	case DeviceReady:
		return MaintenanceState{Status: s, Reason: "device ready for calibration", BlockNewRuns: false}
	case DeviceCalibrating:
		return MaintenanceState{Status: s, Reason: "device already calibrating", BlockNewRuns: true}
	case DeviceRestricted:
		return MaintenanceState{Status: s, Reason: "device restricted after deviation", BlockNewRuns: true}
	case DeviceRetired:
		return MaintenanceState{Status: s, Reason: "device retired", BlockNewRuns: true}
	default:
		return MaintenanceState{Status: s, Reason: "unknown device state", BlockNewRuns: true}
	}
}

// Device 是被校准的实验室设备，包含能力标签与维护状态。
type Device struct {
	ID         string
	Name       string
	Capability string
	Tags       []string
	Status     DeviceStatus
	Notes      string
	Registered time.Time
	UpdatedAt  time.Time
}

// HasTag 判断设备是否具备某个能力标签（大小写不敏感）。
func (d Device) HasTag(tag string) bool {
	if tag == "" {
		return false
	}
	lower := strings.ToLower(tag)
	for _, t := range d.Tags {
		if strings.ToLower(t) == lower {
			return true
		}
	}
	return false
}

// CanSchedule 报告设备是否可被安排到新的校准运行。
func (d Device) CanSchedule() MaintenanceState {
	return d.Status.Evaluate()
}

// NewDeviceInput 是创建设备时的输入参数。
type NewDeviceInput struct {
	Name       string
	Capability string
	Tags       []string
	Notes      string
}

// CanonicalTags 对标签做去重与排序，保证存储后对比稳定。
func CanonicalTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, tag)
	}
	sort.Strings(result)
	return result
}

// NormalizeCapability 将能力标签归一化为小写，便于跨接口比较。
func NormalizeCapability(capability string) string {
	return strings.ToLower(strings.TrimSpace(capability))
}

// Validate 校验设备登记输入，返回规范化后的输入。
func (in NewDeviceInput) Validate() (NewDeviceInput, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return in, NewError(CodeValidation, "device name is required")
	}
	capability := NormalizeCapability(in.Capability)
	if capability == "" {
		return in, NewError(CodeValidation, "device capability is required")
	}
	return NewDeviceInput{
		Name:       name,
		Capability: capability,
		Tags:       CanonicalTags(in.Tags),
		Notes:      strings.TrimSpace(in.Notes),
	}, nil
}
