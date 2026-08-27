package store

import (
	"sort"
	"sync"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

// DeviceRepository 是设备的并发安全内存仓储。
type DeviceRepository struct {
	mu      *sync.RWMutex
	devices map[string]domain.Device
	byName  map[string]string
}

func newDeviceRepository(mu *sync.RWMutex) *DeviceRepository {
	return &DeviceRepository{
		mu:      mu,
		devices: make(map[string]domain.Device),
		byName:  make(map[string]string),
	}
}

// Save 写入或更新一台设备，并维护名称到 ID 的索引。
// 重名登记会返回冲突错误。
func (r *DeviceRepository) Save(d domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.byName[d.Name]; ok && existing != d.ID {
		return domain.NewError(domain.CodeConflict, "device name already exists")
	}
	if prev, ok := r.devices[d.ID]; ok {
		// 名称被修改时清理旧名称索引。
		if prev.Name != d.Name {
			delete(r.byName, prev.Name)
		}
	}
	r.devices[d.ID] = d
	r.byName[d.Name] = d.ID
	return nil
}

// Get 按标识符返回设备，未找到时返回错误。
func (r *DeviceRepository) Get(id string) (domain.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.devices[id]
	if !ok {
		return domain.Device{}, domain.ErrDeviceNotFound
	}
	return d, nil
}

// FindByName 按名称查找设备。
func (r *DeviceRepository) FindByName(name string) (domain.Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byName[name]
	if !ok {
		return domain.Device{}, false
	}
	return r.devices[id], true
}

// List 返回全部设备副本，按标识符排序以稳定输出。
func (r *DeviceRepository) List() []domain.Device {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Device, 0, len(r.devices))
	for _, d := range r.devices {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Apply 在写锁内对设备执行任意变更函数，便于复合更新。
func (r *DeviceRepository) Apply(id string, fn func(*domain.Device) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[id]
	if !ok {
		return domain.ErrDeviceNotFound
	}
	if err := fn(&d); err != nil {
		return err
	}
	if existing, ok := r.byName[d.Name]; ok && existing != d.ID {
		return domain.NewError(domain.CodeConflict, "device name already exists")
	}
	if prev, ok := r.devices[d.ID]; ok && prev.Name != d.Name {
		delete(r.byName, prev.Name)
	}
	r.devices[d.ID] = d
	r.byName[d.Name] = d.ID
	return nil
}

// Count 返回设备总数。
func (r *DeviceRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.devices)
}

// TryReserveForCalibration 在写锁内将设备从 ready 原子地切换到 calibrating。
// 成功表示设备已被本调用独占，可安全创建运行；失败表示设备不可用，
// 返回 MaintenanceState 以便调用方映射为具体的领域错误。
func (r *DeviceRepository) TryReserveForCalibration(id string, now time.Time) (domain.MaintenanceState, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[id]
	if !ok {
		return domain.MaintenanceState{Reason: "device not found", BlockNewRuns: true}, false
	}
	maintenance := d.Status.Evaluate()
	if maintenance.BlockNewRuns {
		return maintenance, false
	}
	d.Status = domain.DeviceCalibrating
	d.UpdatedAt = now
	r.devices[d.ID] = d
	return maintenance, true
}
