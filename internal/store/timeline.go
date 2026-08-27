package store

import (
	"sort"
	"sync"

	"example.com/calibration-orchestrator/internal/domain"
)

// Timeline 记录系统所有状态变化事件，用于审计与回放。
type Timeline struct {
	mu     *sync.RWMutex
	events []domain.Event
}

func newTimeline(mu *sync.RWMutex) *Timeline {
	return &Timeline{mu: mu}
}

// Append 追加一条事件到时间线末尾。
func (t *Timeline) Append(e domain.Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.appendLocked(e)
}

// appendLocked 是 Append 的无锁版本，调用方须已持有写锁。
func (t *Timeline) appendLocked(e domain.Event) {
	t.events = append(t.events, e)
}

// AppendAll 批量追加事件。
func (t *Timeline) AppendAll(events []domain.Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, events...)
}

// All 返回全部事件副本，按发生时间升序。
func (t *Timeline) All() []domain.Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]domain.Event, len(t.events))
	copy(out, t.events)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Occurred.Before(out[j].Occurred)
	})
	return out
}

// ForRun 返回与某次运行相关的事件。
func (t *Timeline) ForRun(runID string) []domain.Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]domain.Event, 0)
	for _, e := range t.events {
		if e.RunID == runID {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Occurred.Before(out[j].Occurred)
	})
	return out
}

// ForDevice 返回与某台设备相关的事件。
func (t *Timeline) ForDevice(deviceID string) []domain.Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]domain.Event, 0)
	for _, e := range t.events {
		if e.DeviceID == deviceID {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Occurred.Before(out[j].Occurred)
	})
	return out
}

// Latest 返回最近 n 条事件；n 超过总数时返回全部。
func (t *Timeline) Latest(n int) []domain.Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if n >= len(t.events) {
		n = len(t.events)
	}
	out := make([]domain.Event, n)
	copy(out, t.events[len(t.events)-n:])
	return out
}

// Count 返回事件总数。
func (t *Timeline) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.events)
}
