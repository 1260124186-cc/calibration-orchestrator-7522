package domain

import (
	"math"
	"time"
)

// PhaseVerdict 描述单阶段测量相对于容差的判定结果。
type PhaseVerdict string

// 阶段判定的三态结论。
const (
	VerdictPass PhaseVerdict = "pass"
	VerdictFail PhaseVerdict = "fail"
	VerdictWarn PhaseVerdict = "warn"
)

// ReadingStatus 反映读数是否在协议允许区间内。
type ReadingStatus string

const (
	ReadingIn         ReadingStatus = "in_range"
	ReadingOut        ReadingStatus = "out_of_range"
	ReadingBorderline ReadingStatus = "borderline"
)

// Measurement 记录一次阶段测量的读数及判定结果。
type Measurement struct {
	ID         string
	RunID      string
	DeviceID   string
	PhaseIndex int
	PhaseKind  PhaseKind
	Reading    float64
	Expected   float64
	Tolerance  float64
	Lower      float64
	Upper      float64
	Unit       string
	Status     ReadingStatus
	Verdict    PhaseVerdict
	Deviation  float64
	Operator   string
	Recorded   time.Time
}

// IsPassing 报告该阶段测量是否通过。
func (m Measurement) IsPassing() bool {
	return m.Verdict == VerdictPass
}

// ShouldHoldPhase 报告异常读数是否需要暂时占用阶段，等待操作员后续处理。
func (m Measurement) ShouldHoldPhase() bool {
	return m.Verdict == VerdictFail
}

// evaluateReading 根据读数与区间关系得出读数状态。
// 当读数位于容差 90% 至 100% 之间时标记为 borderline，提醒复核。
func evaluateReading(phase Phase, reading float64) ReadingStatus {
	if !phase.Contains(reading) {
		return ReadingOut
	}
	deviation := phase.Deviation(reading)
	if phase.Tolerance <= 0 {
		if deviation == 0 {
			return ReadingIn
		}
		return ReadingBorderline
	}
	if deviation/phase.Tolerance >= 0.9 {
		return ReadingBorderline
	}
	return ReadingIn
}

// evaluateVerdict 根据读数状态与容差得出阶段最终判定。
func evaluateVerdict(phase Phase, reading float64) PhaseVerdict {
	status := evaluateReading(phase, reading)
	if status == ReadingOut {
		return VerdictFail
	}
	if status == ReadingBorderline {
		return VerdictWarn
	}
	return VerdictPass
}

// RecordMeasurement 在已知阶段和读数下构造一条测量记录。
// 该函数不校验阶段顺序，顺序由运行/引擎层负责。
func RecordMeasurement(
	id, runID, deviceID string,
	phase Phase,
	reading float64,
	operator string,
	now time.Time,
) Measurement {
	return Measurement{
		ID:         id,
		RunID:      runID,
		DeviceID:   deviceID,
		PhaseIndex: phase.Index,
		PhaseKind:  phase.Kind,
		Reading:    reading,
		Expected:   phase.Expected,
		Tolerance:  phase.Tolerance,
		Lower:      phase.Lower,
		Upper:      phase.Upper,
		Unit:       phase.Unit,
		Status:     evaluateReading(phase, reading),
		Verdict:    evaluateVerdict(phase, reading),
		Deviation:  phase.Deviation(reading),
		Operator:   operator,
		Recorded:   now,
	}
}

// MeasurementInput 描述提交阶段读数时的请求参数。
type MeasurementInput struct {
	PhaseIndex int
	Reading    float64
	Operator   string
}

// Validate 检查读数是否为有限数值、操作员是否填写。
func (in MeasurementInput) Validate() (MeasurementInput, error) {
	operator := trimSpace(in.Operator)
	if operator == "" {
		return in, NewError(CodeValidation, "operator is required")
	}
	if isNaN(in.Reading) || isInf(in.Reading) {
		return in, NewError(CodeValidation, "reading must be finite")
	}
	return MeasurementInput{
		PhaseIndex: in.PhaseIndex,
		Reading:    in.Reading,
		Operator:   operator,
	}, nil
}

// isNaN/isInf 使用 math 包做标准判定，避免在文件间重复实现。
func isNaN(v float64) bool { return math.IsNaN(v) }
func isInf(v float64) bool { return math.IsInf(v, 0) }
