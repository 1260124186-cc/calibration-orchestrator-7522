package store

import (
	"testing"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

func TestReadQueriesReleaseSharedLocksBeforeWrites(t *testing.T) {
	cases := []struct {
		name  string
		query func(*Store)
		write func(*Store) error
	}{
		{"devices", func(s *Store) { s.Devices().List() }, func(s *Store) error { return s.Devices().Save(domain.Device{ID: "d1", Name: "d1", Capability: "thermal", Status: domain.DeviceReady}) }},
		{"runs", func(s *Store) { s.Runs().List() }, func(s *Store) error { return s.Runs().Save(domain.CalibrationRun{ID: "r1", DeviceID: "d1", Status: domain.RunPlanned}) }},
		{"measurements", func(s *Store) { s.Measurements().ForRun("r1") }, func(s *Store) error { return s.Measurements().Save(domain.Measurement{ID: "m1", RunID: "r1", PhaseIndex: 0}) }},
		{"reviews", func(s *Store) { s.Reviews().List() }, func(s *Store) error { return s.Reviews().Save(domain.Review{ID: "v1", RunID: "r1", Decision: domain.ReviewAccept}) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			tc.query(s)
			done := make(chan error, 1)
			go func() { done <- tc.write(s) }()
			select {
			case err := <-done:
				if err != nil { t.Fatalf("write failed: %v", err) }
			case <-time.After(150 * time.Millisecond):
				t.Fatal("successful read left the shared lock held and blocked the following write")
			}
		})
	}
}
