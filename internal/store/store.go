package store

import (
	"sync"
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
