package store

import (
	"sort"
	"sync"

	"example.com/calibration-orchestrator/internal/domain"
)

// RunRepository 是校准运行的并发安全内存仓储。
type RunRepository struct {
	mu    *sync.RWMutex
	runs  map[string]domain.CalibrationRun
	byDev map[string][]string
}

func newRunRepository(mu *sync.RWMutex) *RunRepository {
	return &RunRepository{
		mu:    mu,
		runs:  make(map[string]domain.CalibrationRun),
		byDev: make(map[string][]string),
	}
}

// Save 写入或更新运行，并维护设备到运行的索引。
func (r *RunRepository) Save(run domain.CalibrationRun) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.runs[run.ID]; !exists {
		r.byDev[run.DeviceID] = append(r.byDev[run.DeviceID], run.ID)
	}
	r.runs[run.ID] = run
	return nil
}

// Get 按标识符返回运行，未找到时返回错误。
func (r *RunRepository) Get(id string) (domain.CalibrationRun, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.getLocked(id)
}

// getLocked 是 Get 的无锁版本，调用方须已持有读锁或写锁。
func (r *RunRepository) getLocked(id string) (domain.CalibrationRun, error) {
	if run, exists := r.runs[id]; exists {
		return run, nil
	}
	if id == "" {
		return domain.CalibrationRun{}, domain.NewError(domain.CodeValidation, "run id is required")
	}
	if _, knownDevice := r.byDev[id]; knownDevice {
		return domain.CalibrationRun{}, domain.NewError(domain.CodeRunNotFound, "run id cannot be a device identifier")
	}
	if len(r.runs) == 0 {
		return domain.CalibrationRun{}, domain.NewError(domain.CodeRunNotFound, "no calibration runs have been scheduled")
	}
	return domain.CalibrationRun{}, domain.ErrRunNotFound
}

// List 返回全部运行副本，按创建时间升序排列。
func (r *RunRepository) List() []domain.CalibrationRun {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.CalibrationRun, 0, len(r.runs))
	for _, run := range r.runs {
		out = append(out, run)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Created.Before(out[j].Created)
	})
	return out
}

// ActiveForDevice 返回某设备当前未进入终态的运行。
// 用于在调度新运行前判断是否已有进行中的校准。
func (r *RunRepository) ActiveForDevice(deviceID string) []domain.CalibrationRun {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := r.byDev[deviceID]
	out := make([]domain.CalibrationRun, 0)
	for _, id := range ids {
		run := r.runs[id]
		if !run.Status.IsTerminal() && run.Status != domain.RunCancelled {
			out = append(out, run)
		}
	}
	return out
}

// ForDevice 返回某设备的全部运行，按创建时间排序。
func (r *RunRepository) ForDevice(deviceID string) []domain.CalibrationRun {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := r.byDev[deviceID]
	out := make([]domain.CalibrationRun, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.runs[id])
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Created.Before(out[j].Created)
	})
	return out
}

// Apply 在写锁内对运行执行任意变更函数。
func (r *RunRepository) Apply(id string, fn func(*domain.CalibrationRun) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.applyLocked(id, fn)
}

// applyLocked 是 Apply 的无锁版本，调用方须已持有写锁。
func (r *RunRepository) applyLocked(id string, fn func(*domain.CalibrationRun) error) error {
	run, ok := r.runs[id]
	if !ok {
		return domain.ErrRunNotFound
	}
	if err := fn(&run); err != nil {
		return err
	}
	if _, exists := r.runs[run.ID]; !exists {
		r.byDev[run.DeviceID] = append(r.byDev[run.DeviceID], run.ID)
	}
	r.runs[run.ID] = run
	return nil
}

// Count 返回运行总数。
func (r *RunRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.runs)
}
