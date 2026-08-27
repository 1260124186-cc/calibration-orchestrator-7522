package store

import (
	"testing"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

func TestRunTimelineExcludesOtherRunSchedule(t *testing.T) {
	timeline := New().Timeline()
	timeline.Append(domain.NewEvent("event-a", domain.EventRunScheduled, "run-a", "device-a", "scheduled", time.Now()))
	if events := timeline.ForRun("run-b"); len(events) != 0 {
		t.Fatalf("run-b timeline contains %d unrelated events", len(events))
	}
}
