package domain

import (
	"testing"
	"time"
)

func TestDeviceStatusCanCalibrate(t *testing.T) {
	cases := []struct {
		status DeviceStatus
		want   bool
	}{
		{DeviceReady, true},
		{DeviceCalibrating, false},
		{DeviceRestricted, false},
		{DeviceRetired, false},
	}
	for _, c := range cases {
		if got := c.status.CanCalibrate(); got != c.want {
			t.Errorf("%s.CanCalibrate() = %v, want %v", c.status, got, c.want)
		}
	}
}

func TestDeviceHasTag(t *testing.T) {
	d := Device{Tags: []string{"Thermal", "Lab"}}
	if !d.HasTag("thermal") {
		t.Errorf("expected case-insensitive tag match")
	}
	if d.HasTag("pressure") {
		t.Errorf("unexpected tag match for pressure")
	}
	if d.HasTag("") {
		t.Errorf("empty tag should not match")
	}
}

func TestCanonicalTagsDedupAndSort(t *testing.T) {
	got := CanonicalTags([]string{" b ", "a", "B", "", "c"})
	want := []string{"a", "b", "c"}
	assertSliceEqual(t, got, want)
}

func TestNormalizeCapability(t *testing.T) {
	if got := NormalizeCapability("  Thermal "); got != "thermal" {
		t.Errorf("expected lowercased trimmed capability, got %q", got)
	}
}

func TestNewDeviceInputValidate(t *testing.T) {
	if _, err := (NewDeviceInput{Name: "", Capability: "x"}).Validate(); err == nil {
		t.Fatalf("expected error for empty name")
	}
	if _, err := (NewDeviceInput{Name: "x", Capability: ""}).Validate(); err == nil {
		t.Fatalf("expected error for empty capability")
	}
	norm, err := (NewDeviceInput{Name: " Probe ", Capability: "TEMP", Tags: []string{"a", "A"}}).Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm.Name != "Probe" {
		t.Errorf("expected trimmed name, got %q", norm.Name)
	}
	if norm.Capability != "temp" {
		t.Errorf("expected normalized capability, got %q", norm.Capability)
	}
	if len(norm.Tags) != 1 {
		t.Errorf("expected deduplicated tags, got %v", norm.Tags)
	}
}

func TestProtocolValidate(t *testing.T) {
	empty := Protocol{Name: "p", Capability: "x", Phases: nil}
	if err := empty.Validate(); err != ErrProtocolEmpty {
		t.Fatalf("expected ErrProtocolEmpty, got %v", err)
	}
	bad := Protocol{
		Name:       "p",
		Capability: "x",
		Phases: []Phase{
			{Index: 0, Expected: 5, Tolerance: -1, Lower: 0, Upper: 10, Unit: "u"},
		},
	}
	if err := bad.Validate(); err == nil {
		t.Fatalf("expected validation error for negative tolerance")
	}
	good := Protocol{
		Name:       "p",
		Capability: "x",
		Phases: []Phase{
			{Index: 0, Expected: 5, Tolerance: 1, Lower: 0, Upper: 10, Unit: "u"},
		},
	}
	if err := good.Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestPhaseContainsAndDeviation(t *testing.T) {
	p := Phase{Index: 0, Expected: 10, Tolerance: 1, Lower: 8, Upper: 12}
	if !p.Contains(10) {
		t.Fatal("expected reading 10 to be within range")
	}
	if p.Contains(13) {
		t.Fatal("expected reading 13 to be out of range")
	}
	if dev := p.Deviation(11); dev != 1 {
		t.Errorf("expected deviation 1, got %v", dev)
	}
	if !p.WithinTolerance(10.5) {
		t.Error("expected reading within tolerance")
	}
}

func TestRecordMeasurementVerdicts(t *testing.T) {
	phase := Phase{Index: 0, Expected: 10, Tolerance: 1, Lower: 8, Upper: 12}
	m := RecordMeasurement("m1", "r1", "d1", phase, 10, "op", time.Time{})
	if m.Verdict != VerdictPass {
		t.Errorf("expected pass, got %s", m.Verdict)
	}
	mWarn := RecordMeasurement("m2", "r1", "d1", phase, 10.95, "op", time.Time{})
	if mWarn.Verdict != VerdictWarn {
		t.Errorf("expected warn, got %s", mWarn.Verdict)
	}
	mFail := RecordMeasurement("m3", "r1", "d1", phase, 50, "op", time.Time{})
	if mFail.Verdict != VerdictFail {
		t.Errorf("expected fail, got %s", mFail.Verdict)
	}
}

func TestMeasurementInputValidate(t *testing.T) {
	if _, err := (MeasurementInput{PhaseIndex: 0, Reading: 1, Operator: ""}).Validate(); err == nil {
		t.Fatal("expected error for empty operator")
	}
	norm, err := (MeasurementInput{PhaseIndex: 1, Reading: 3.14, Operator: " op "}).Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm.Operator != "op" {
		t.Errorf("expected trimmed operator, got %q", norm.Operator)
	}
}

func TestRunStatusTransitions(t *testing.T) {
	r := CalibrationRun{Status: RunPlanned}
	if err := r.Start(time.Time{}); err != nil {
		t.Fatalf("unexpected start error: %v", err)
	}
	if r.Status != RunRunning {
		t.Errorf("expected running, got %s", r.Status)
	}
	// 再次启动不应报错，保持幂等。
	if err := r.Start(time.Time{}); err != nil {
		t.Fatalf("unexpected start error on re-entry: %v", err)
	}
	r.MarkAwaitingReview(time.Time{})
	if r.Status != RunAwaitingReview {
		t.Fatalf("expected awaiting_review, got %s", r.Status)
	}
	r.Approve(time.Time{})
	if r.Status != RunApproved {
		t.Fatalf("expected approved, got %s", r.Status)
	}
}

func TestRunStartRejectsNonPlanned(t *testing.T) {
	r := CalibrationRun{Status: RunAwaitingReview}
	if err := r.Start(time.Time{}); err == nil {
		t.Fatal("expected error starting non-planned run")
	}
}

func TestRunCancel(t *testing.T) {
	r := CalibrationRun{Status: RunPlanned}
	if err := r.Cancel(time.Time{}); err != nil {
		t.Fatalf("unexpected cancel error: %v", err)
	}
	if r.Status != RunCancelled {
		t.Fatalf("expected cancelled, got %s", r.Status)
	}
	// 已进入待复核的运行不能取消。
	r2 := CalibrationRun{Status: RunAwaitingReview}
	if err := r2.Cancel(time.Time{}); err == nil {
		t.Fatal("expected error cancelling awaiting_review run")
	}
}

func TestRunCompletedPhases(t *testing.T) {
	r := CalibrationRun{
		ID:       "r1",
		Protocol: Protocol{Phases: []Phase{{Index: 0}, {Index: 1}}},
	}
	measurements := []Measurement{
		{RunID: "r1", PhaseIndex: 0, Verdict: VerdictPass},
		{RunID: "r1", PhaseIndex: 1, Verdict: VerdictPass},
	}
	if !r.IsComplete(measurements) {
		t.Fatal("expected run complete")
	}
	if next := r.NextPhaseIndex(measurements); next != -1 {
		t.Errorf("expected next index -1, got %d", next)
	}
	measurements = []Measurement{{RunID: "r1", PhaseIndex: 0, Verdict: VerdictPass}}
	if next := r.NextPhaseIndex(measurements); next != 1 {
		t.Errorf("expected next index 1, got %d", next)
	}
	if r.AllPhasesPass(measurements) {
		t.Fatal("expected incomplete run not all pass")
	}
}

func TestDecideDeviceImpact(t *testing.T) {
	device := Device{ID: "d1", Status: DeviceCalibrating}
	run := CalibrationRun{ID: "r1", Protocol: Protocol{Phases: []Phase{{Index: 0}}}}
	// 全部通过的测量。
	measurements := []Measurement{{RunID: "r1", PhaseIndex: 0, Verdict: VerdictPass}}
	impact := DecideDeviceImpact(device, run, ReviewAccept, measurements)
	if impact.NextStatus != DeviceReady {
		t.Errorf("expected ready after accept, got %s", impact.NextStatus)
	}
	if impact.Restrict {
		t.Error("expected no restriction after successful accept")
	}
	// 拒绝应限制设备。
	impact = DecideDeviceImpact(device, run, ReviewReject, measurements)
	if !impact.Restrict {
		t.Error("expected restriction after reject")
	}
	if impact.NextStatus != DeviceRestricted {
		t.Errorf("expected restricted, got %s", impact.NextStatus)
	}
}

func TestReviewInputValidate(t *testing.T) {
	if _, err := (NewRunReviewInput{Decision: ReviewDecision("maybe"), Reviewer: "r"}).Validate(); err == nil {
		t.Fatal("expected error for invalid decision")
	}
	if _, err := (NewRunReviewInput{Decision: ReviewAccept, Reviewer: ""}).Validate(); err == nil {
		t.Fatal("expected error for empty reviewer")
	}
	norm, err := (NewRunReviewInput{Decision: ReviewAccept, Reviewer: " rev ", Comment: " ok "}).Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm.Reviewer != "rev" {
		t.Errorf("expected trimmed reviewer, got %q", norm.Reviewer)
	}
}

func TestComposeReview(t *testing.T) {
	review := ComposeReview("rev1", "run1", NewRunReviewInput{
		Decision: ReviewAccept,
		Reviewer: "rev",
	}, DeviceImpact{NextStatus: DeviceReady}, time.Time{})
	if review.Outcome != OutcomeApproved {
		t.Errorf("expected approved outcome, got %s", review.Outcome)
	}
	review2 := ComposeReview("rev2", "run1", NewRunReviewInput{
		Decision: ReviewReject,
		Reviewer: "rev",
	}, DeviceImpact{NextStatus: DeviceRestricted}, time.Time{})
	if review2.Outcome != OutcomeRejected {
		t.Errorf("expected rejected outcome, got %s", review2.Outcome)
	}
}

func TestBuildSummary(t *testing.T) {
	run := CalibrationRun{
		ID:         "r1",
		DeviceID:   "d1",
		Capability: "thermal",
		Protocol: Protocol{
			Name: "proto",
			Phases: []Phase{
				{Index: 0, Kind: PhaseZero, Expected: 0, Tolerance: 0.5, Lower: -1, Upper: 1, Unit: "C"},
				{Index: 1, Kind: PhaseSpan, Expected: 100, Tolerance: 1, Lower: 95, Upper: 105, Unit: "C"},
			},
		},
	}
	measurements := []Measurement{
		{RunID: "r1", PhaseIndex: 0, Verdict: VerdictPass, Deviation: 0},
		{RunID: "r1", PhaseIndex: 1, Verdict: VerdictWarn, Deviation: 0.95},
	}
	summary := BuildSummary(run, measurements, time.Time{})
	if summary.PhaseCount != 2 {
		t.Errorf("expected 2 phases, got %d", summary.PhaseCount)
	}
	if summary.CompletedCount != 2 {
		t.Errorf("expected 2 completed, got %d", summary.CompletedCount)
	}
	if summary.PassCount != 1 || summary.WarnCount != 1 {
		t.Errorf("unexpected pass/warn counts: pass=%d warn=%d", summary.PassCount, summary.WarnCount)
	}
	if summary.OverallVerdict != VerdictWarn {
		t.Errorf("expected warn overall, got %s", summary.OverallVerdict)
	}
	if summary.MaxDeviation != 0.95 {
		t.Errorf("expected max deviation 0.95, got %v", summary.MaxDeviation)
	}
	if !summary.HasDeviation {
		t.Error("expected has deviation")
	}
	// 缺少一个阶段的摘要应标记为未完成。
	missing := BuildSummary(run, measurements[:1], time.Time{})
	if missing.Complete {
		t.Error("expected incomplete summary")
	}
}

func TestCatalog(t *testing.T) {
	c := DefaultCatalog()
	thermal, ok := c.ForCapability("thermal")
	if !ok {
		t.Fatal("expected thermal protocol in catalog")
	}
	if thermal.Capability != "thermal" {
		t.Errorf("expected thermal capability, got %q", thermal.Capability)
	}
	if _, ok := c.Get("optical-linearity"); !ok {
		t.Error("expected optical-linearity in catalog")
	}
	all := c.All()
	if len(all) == 0 {
		t.Error("expected non-empty catalog")
	}
	if _, ok := c.ForCapability("nonexistent"); ok {
		t.Error("expected no match for unknown capability")
	}
}

func TestNewIDUnique(t *testing.T) {
	seen := make(map[string]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewID(DeviceIDPrefix)
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id generated: %s", id)
		}
		seen[id] = struct{}{}
	}
	id := NewID("dev")
	if len(id) < 4 || id[:4] != "dev_" {
		t.Errorf("expected id with prefix dev_, got %q", id)
	}
}

func TestAsCode(t *testing.T) {
	if got := AsCode(ErrDeviceNotFound); got != CodeDeviceNotFound {
		t.Errorf("expected CodeDeviceNotFound, got %s", got)
	}
	if got := AsCode(nil); got != CodeUnknown {
		t.Errorf("expected CodeUnknown for nil, got %s", got)
	}
	wrapped := WrapError(CodeConflict, "wrapped", ErrRunNotFound)
	if got := AsCode(wrapped); got != CodeConflict {
		t.Errorf("expected CodeConflict for wrapped, got %s", got)
	}
}

func TestClock(t *testing.T) {
	fixed := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	c := FixedClock{T: fixed}
	if !c.Now().Equal(fixed) {
		t.Errorf("expected fixed time, got %v", c.Now())
	}
	if (SystemClock{}).Now().IsZero() {
		t.Error("expected non-zero system time")
	}
}

func assertSliceEqual(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slice length mismatch: got %v want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("slice mismatch at %d: got %q want %q", i, got[i], want[i])
		}
	}
}
