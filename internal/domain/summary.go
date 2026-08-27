package domain

import "time"

// DeviationSummary 汇总一次校准运行所有阶段测量结果，供复核员快速判断。
type DeviationSummary struct {
	RunID          string         `json:"run_id"`
	DeviceID       string         `json:"device_id"`
	DeviceName     string         `json:"device_name"`
	Capability     string         `json:"capability"`
	ProtocolName   string         `json:"protocol_name"`
	Status         RunStatus      `json:"status"`
	PhaseCount     int            `json:"phase_count"`
	CompletedCount int            `json:"completed_count"`
	PassCount      int            `json:"pass_count"`
	WarnCount      int            `json:"warn_count"`
	FailCount      int            `json:"fail_count"`
	MaxDeviation   float64        `json:"max_deviation"`
	MeanDeviation  float64        `json:"mean_deviation"`
	HasDeviation   bool           `json:"has_deviation"`
	Complete       bool           `json:"complete"`
	PhaseResults   []PhaseSummary `json:"phase_results"`
	OverallVerdict PhaseVerdict   `json:"overall_verdict"`
	GeneratedAt    time.Time      `json:"generated_at"`
}

// PhaseSummary 描述单个阶段的测量摘要。
type PhaseSummary struct {
	Index     int           `json:"index"`
	Kind      PhaseKind     `json:"kind"`
	Expected  float64       `json:"expected"`
	Reading   float64       `json:"reading"`
	Deviation float64       `json:"deviation"`
	Tolerance float64       `json:"tolerance"`
	Unit      string        `json:"unit"`
	Status    ReadingStatus `json:"status"`
	Verdict   PhaseVerdict  `json:"verdict"`
	Operator  string        `json:"operator"`
	Recorded  time.Time     `json:"recorded"`
	Recorded_ bool          `json:"recorded"`
}

// BuildSummary 根据运行与测量记录构造偏差摘要。
// 未完成阶段会被标记为未记录，便于复核员发现遗漏。
func BuildSummary(run CalibrationRun, measurements []Measurement, now time.Time) DeviationSummary {
	byPhase := make(map[int]Measurement, run.Protocol.PhaseCount())
	for _, m := range measurements {
		if m.RunID == run.ID {
			byPhase[m.PhaseIndex] = m
		}
	}
	results := make([]PhaseSummary, 0, run.Protocol.PhaseCount())
	var pass, warn, fail, sum, max float64
	var hasDeviation bool
	complete := true
	for i := 0; i < run.Protocol.PhaseCount(); i++ {
		phase, _ := run.Protocol.PhaseAt(i)
		ps := PhaseSummary{
			Index:     phase.Index,
			Kind:      phase.Kind,
			Expected:  phase.Expected,
			Tolerance: phase.Tolerance,
			Unit:      phase.Unit,
		}
		if m, ok := byPhase[i]; ok {
			ps.Reading = m.Reading
			ps.Deviation = m.Deviation
			ps.Status = m.Status
			ps.Verdict = m.Verdict
			ps.Operator = m.Operator
			ps.Recorded = m.Recorded
			ps.Recorded_ = true
			switch m.Verdict {
			case VerdictPass:
				pass++
			case VerdictWarn:
				warn++
				hasDeviation = true
			case VerdictFail:
				fail++
				hasDeviation = true
			}
			sum += m.Deviation
			if m.Deviation > max {
				max = m.Deviation
			}
		} else {
			complete = false
			ps.Verdict = VerdictFail
			ps.Status = ReadingOut
		}
		results = append(results, ps)
	}
	overall := VerdictPass
	if fail > 0 {
		overall = VerdictFail
	} else if warn > 0 {
		overall = VerdictWarn
	}
	mean := 0.0
	if completed := pass + warn + fail; completed > 0 {
		mean = sum / completed
	}
	return DeviationSummary{
		RunID:          run.ID,
		DeviceID:       run.DeviceID,
		DeviceName:     run.DeviceName,
		Capability:     run.Capability,
		ProtocolName:   run.Protocol.Name,
		Status:         run.Status,
		PhaseCount:     run.Protocol.PhaseCount(),
		CompletedCount: len(byPhase),
		PassCount:      int(pass),
		WarnCount:      int(warn),
		FailCount:      int(fail),
		MaxDeviation:   max,
		MeanDeviation:  mean,
		HasDeviation:   hasDeviation || !complete,
		Complete:       complete,
		PhaseResults:   results,
		OverallVerdict: overall,
		GeneratedAt:    now,
	}
}
