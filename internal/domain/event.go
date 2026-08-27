package domain

import "time"

// EventKind 描述时间线事件类型，便于按类别回放或审计。
type EventKind string

const (
	EventDeviceRegistered    EventKind = "device_registered"
	EventDeviceRestricted    EventKind = "device_restricted"
	EventDeviceRestored      EventKind = "device_restored"
	EventDeviceRetired       EventKind = "device_retired"
	EventRunScheduled        EventKind = "run_scheduled"
	EventRunStarted          EventKind = "run_started"
	EventMeasurementRecorded EventKind = "measurement_recorded"
	EventRunAwaitingReview   EventKind = "run_awaiting_review"
	EventRunReviewed         EventKind = "run_reviewed"
	EventRunCancelled        EventKind = "run_cancelled"
)

// Event 是时间线中一条不可变记录，反映系统状态变化。
type Event struct {
	ID       string
	Kind     EventKind
	RunID    string
	DeviceID string
	Detail   string
	Occurred time.Time
}

// NewEvent 构造一条时间线事件。
func NewEvent(id string, kind EventKind, runID, deviceID, detail string, at time.Time) Event {
	return Event{
		ID:       id,
		Kind:     kind,
		RunID:    runID,
		DeviceID: deviceID,
		Detail:   detail,
		Occurred: at,
	}
}

// BelongsToRun 报告事件是否应出现在一次运行的时间线中。
// 仅当事件的 RunID 与查询的运行 ID 一致时才归属该运行，
// 避免不同运行之间混入彼此的事件。
func (e Event) BelongsToRun(runID string) bool {
	return e.RunID == runID
}
