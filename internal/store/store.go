package store

import (
	"sync"

	"example.com/calibration-orchestrator/internal/domain"
)

// Store 持有所有实体的并发安全内存仓储以及时间线。
// 它是进程内的离线存储，进程结束即销毁。
type Store struct {
	mu           sync.RWMutex
	devices      *DeviceRepository
	runs         *RunRepository
	measurements *MeasurementRepository
	reviews      *ReviewRepository
	timeline     *Timeline
}

// New 构造一个空存储，各仓储共享同一把读写锁以保证跨实体一致性。
func New() *Store {
	var mu sync.RWMutex
	s := &Store{mu: mu}
	s.devices = newDeviceRepository(&mu)
	s.runs = newRunRepository(&mu)
	s.measurements = newMeasurementRepository(&mu)
	s.reviews = newReviewRepository(&mu)
	s.timeline = newTimeline(&mu)
	return s
}

// Devices 返回设备仓储。
func (s *Store) Devices() *DeviceRepository { return s.devices }

// Runs 返回运行仓储。
func (s *Store) Runs() *RunRepository { return s.runs }

// Measurements 返回测量仓储。
func (s *Store) Measurements() *MeasurementRepository { return s.measurements }

// Reviews 返回复核仓储。
func (s *Store) Reviews() *ReviewRepository { return s.reviews }

// Timeline 返回时间线。
func (s *Store) Timeline() *Timeline { return s.timeline }

// Lock 返回共享写锁指针，便于跨实体事务式更新。
func (s *Store) Lock() *sync.RWMutex { return &s.mu }

// WithWriteLock 在独占写锁下执行 fn，确保复合操作原子完成。
func (s *Store) WithWriteLock(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}

// Txn 提供在已持锁环境下操作各仓储内部实现的句柄。
// 它仅供引擎层在 WithWriteLock 回调中使用，禁止跨调用持有。
type Txn struct {
	devices      *DeviceRepository
	runs         *RunRepository
	measurements *MeasurementRepository
	reviews      *ReviewRepository
	timeline     *Timeline
}

// Txn 返回一个事务句柄，须在 WithWriteLock 回调中使用。
func (s *Store) Txn() *Txn {
	return &Txn{
		devices:      s.devices,
		runs:         s.runs,
		measurements: s.measurements,
		reviews:      s.reviews,
		timeline:     s.timeline,
	}
}

// Run 获取运行（无锁版，须处于事务中）。
func (t *Txn) Run(id string) (domain.CalibrationRun, error) {
	return t.runs.getLocked(id)
}

// ApplyRun 对运行执行变更（无锁版，须处于事务中）。
func (t *Txn) ApplyRun(id string, fn func(*domain.CalibrationRun) error) error {
	return t.runs.applyLocked(id, fn)
}

// Device 获取设备（无锁版，须处于事务中）。
func (t *Txn) Device(id string) (domain.Device, error) {
	return t.devices.getLocked(id)
}

// ApplyDevice 对设备执行变更（无锁版，须处于事务中）。
func (t *Txn) ApplyDevice(id string, fn func(*domain.Device) error) error {
	return t.devices.applyLocked(id, fn)
}

// MeasurementsForRun 返回运行测量（无锁版，须处于事务中）。
func (t *Txn) MeasurementsForRun(runID string) []domain.Measurement {
	return t.measurements.forRunLocked(runID)
}

// SaveReview 写入复核（无锁版，须处于事务中）。
func (t *Txn) SaveReview(review domain.Review) error {
	return t.reviews.saveLocked(review)
}

// HasReview 报告运行是否已复核（无锁版，须处于事务中）。
func (t *Txn) HasReview(runID string) bool {
	_, exists := t.reviews.byRun[runID]
	return exists
}

// AppendEvent 追加时间线事件（无锁版，须处于事务中）。
func (t *Txn) AppendEvent(e domain.Event) {
	t.timeline.appendLocked(e)
}
