package store

import (
	"testing"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

func newTestStore() *Store { return New() }

func TestDeviceRepositorySaveGet(t *testing.T) {
	s := newTestStore()
	d := domain.Device{ID: "d1", Name: "probe-1", Capability: "thermal", Status: domain.DeviceReady}
	if err := s.Devices().Save(d); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := s.Devices().Get("d1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "probe-1" {
		t.Errorf("unexpected name %q", got.Name)
	}
	if found, ok := s.Devices().FindByName("probe-1"); !ok || found.ID != "d1" {
		t.Error("expected to find device by name")
	}
	if _, err := s.Devices().Get("missing"); err == nil {
		t.Error("expected error for missing device")
	}
}

func TestDeviceRepositoryDuplicateName(t *testing.T) {
	s := newTestStore()
	d1 := domain.Device{ID: "d1", Name: "dup", Capability: "x", Status: domain.DeviceReady}
	if err := s.Devices().Save(d1); err != nil {
		t.Fatalf("save d1: %v", err)
	}
	d2 := domain.Device{ID: "d2", Name: "dup", Capability: "x", Status: domain.DeviceReady}
	if err := s.Devices().Save(d2); err == nil {
		t.Fatal("expected conflict on duplicate name")
	}
}

func TestDeviceRepositoryApply(t *testing.T) {
	s := newTestStore()
	d := domain.Device{ID: "d1", Name: "probe", Capability: "x", Status: domain.DeviceReady}
	_ = s.Devices().Save(d)
	err := s.Devices().Apply("d1", func(device *domain.Device) error {
		device.Status = domain.DeviceRestricted
		device.UpdatedAt = time.Now()
		return nil
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	got, _ := s.Devices().Get("d1")
	if got.Status != domain.DeviceRestricted {
		t.Errorf("expected restricted, got %s", got.Status)
	}
}

func TestRunRepositorySaveList(t *testing.T) {
	s := newTestStore()
	r1 := domain.CalibrationRun{ID: "r1", DeviceID: "d1", Status: domain.RunPlanned, Created: time.Now()}
	r2 := domain.CalibrationRun{ID: "r2", DeviceID: "d1", Status: domain.RunApproved, Created: time.Now().Add(time.Second)}
	_ = s.Runs().Save(r1)
	_ = s.Runs().Save(r2)
	runs := s.Runs().ForDevice("d1")
	if len(runs) != 2 {
		t.Fatalf("expected 2 runs, got %d", len(runs))
	}
	if runs[0].ID != "r1" {
		t.Errorf("expected r1 first, got %s", runs[0].ID)
	}
	active := s.Runs().ActiveForDevice("d1")
	if len(active) != 1 || active[0].ID != "r1" {
		t.Errorf("expected r1 active, got %v", active)
	}
}

func TestRunRepositoryApply(t *testing.T) {
	s := newTestStore()
	r := domain.CalibrationRun{ID: "r1", DeviceID: "d1", Status: domain.RunPlanned}
	_ = s.Runs().Save(r)
	err := s.Runs().Apply("r1", func(run *domain.CalibrationRun) error {
		run.Status = domain.RunRunning
		return nil
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	got, _ := s.Runs().Get("r1")
	if got.Status != domain.RunRunning {
		t.Errorf("expected running, got %s", got.Status)
	}
	if err := s.Runs().Apply("missing", func(*domain.CalibrationRun) error { return nil }); err == nil {
		t.Error("expected error applying to missing run")
	}
}

func TestMeasurementRepositorySaveDuplicate(t *testing.T) {
	s := newTestStore()
	m := domain.Measurement{ID: "m1", RunID: "r1", PhaseIndex: 0}
	if err := s.Measurements().Save(m); err != nil {
		t.Fatalf("save: %v", err)
	}
	dup := domain.Measurement{ID: "m2", RunID: "r1", PhaseIndex: 0}
	if err := s.Measurements().Save(dup); err == nil {
		t.Fatal("expected duplicate phase error")
	}
	if !s.Measurements().HasPhase("r1", 0) {
		t.Error("expected phase recorded")
	}
	if s.Measurements().HasPhase("r1", 1) {
		t.Error("expected phase 1 not recorded")
	}
}

func TestMeasurementRepositoryForRunOrder(t *testing.T) {
	s := newTestStore()
	_ = s.Measurements().Save(domain.Measurement{ID: "m2", RunID: "r1", PhaseIndex: 1})
	_ = s.Measurements().Save(domain.Measurement{ID: "m0", RunID: "r1", PhaseIndex: 0})
	ms := s.Measurements().ForRun("r1")
	if len(ms) != 2 {
		t.Fatalf("expected 2 measurements, got %d", len(ms))
	}
	if ms[0].PhaseIndex != 0 {
		t.Errorf("expected first measurement phase 0, got %d", ms[0].PhaseIndex)
	}
}

func TestReviewRepositorySaveConflict(t *testing.T) {
	s := newTestStore()
	rev := domain.Review{ID: "v1", RunID: "r1", Decision: domain.ReviewAccept}
	if err := s.Reviews().Save(rev); err != nil {
		t.Fatalf("save: %v", err)
	}
	dup := domain.Review{ID: "v2", RunID: "r1", Decision: domain.ReviewReject}
	if err := s.Reviews().Save(dup); err == nil {
		t.Fatal("expected conflict on duplicate review")
	}
	if !s.Reviews().HasReview("r1") {
		t.Error("expected review present")
	}
	got, ok := s.Reviews().ForRun("r1")
	if !ok || got.ID != "v1" {
		t.Error("expected to find review for run")
	}
}

func TestTimelineAppendAndQuery(t *testing.T) {
	s := newTestStore()
	timeline := s.Timeline()
	timeline.Append(domain.NewEvent("e1", domain.EventRunScheduled, "r1", "d1", "scheduled", time.Now()))
	timeline.Append(domain.NewEvent("e2", domain.EventRunReviewed, "r1", "d1", "reviewed", time.Now().Add(time.Millisecond)))
	timeline.Append(domain.NewEvent("e3", domain.EventDeviceRegistered, "", "d2", "registered", time.Now()))
	if timeline.Count() != 3 {
		t.Fatalf("expected 3 events, got %d", timeline.Count())
	}
	runEvents := timeline.ForRun("r1")
	if len(runEvents) != 2 {
		t.Errorf("expected 2 run events, got %d", len(runEvents))
	}
	deviceEvents := timeline.ForDevice("d1")
	if len(deviceEvents) != 2 {
		t.Errorf("expected 2 device events, got %d", len(deviceEvents))
	}
	latest := timeline.Latest(1)
	if len(latest) != 1 {
		t.Fatalf("expected 1 latest event, got %d", len(latest))
	}
	all := timeline.All()
	if len(all) != 3 {
		t.Errorf("expected 3 events, got %d", len(all))
	}
}

func TestStoreWithWriteLock(t *testing.T) {
	s := newTestStore()
	ran := false
	s.WithWriteLock(func() { ran = true })
	if !ran {
		t.Error("expected WithWriteLock callback to run")
	}
}

func TestItoa(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{5, "5"},
		{42, "42"},
		{100, "100"},
	}
	for _, c := range cases {
		if got := itoa(c.in); got != c.want {
			t.Errorf("itoa(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}
