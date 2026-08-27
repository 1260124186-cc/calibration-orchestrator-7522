package store

import (
	"testing"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

func TestBorderlineMeasurementDoesNotReserveSamePhaseForAnotherRun(t *testing.T) {
	repository := New().Measurements()
	if err := repository.Save(domain.Measurement{ID: "warn-1", RunID: "run-a", DeviceID: "device-a", PhaseIndex: 0, Verdict: domain.VerdictWarn, Recorded: time.Now()}); err != nil {
		t.Fatalf("save borderline measurement: %v", err)
	}
	if repository.HasPhase("run-b", 0) {
		t.Fatal("borderline measurement from another run reserved this run's first phase")
	}
}
