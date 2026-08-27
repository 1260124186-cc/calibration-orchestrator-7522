package engine

import (
	"example.com/calibration-orchestrator/internal/domain"
)

// RecordMeasurementInput 是提交阶段读数时的入参。
type RecordMeasurementInput struct {
	RunID      string
	PhaseIndex int
	Reading    float64
	Operator   string
}

// RecordMeasurementResult 汇总一次测量提交的副作用，便于上层返回。
type RecordMeasurementResult struct {
	Measurement    domain.Measurement
	Run            domain.CalibrationRun
	Summary        domain.DeviationSummary
	RunComplete    bool
	AwaitingReview bool
}

// RecordMeasurement 处理一次阶段读数提交。
// 服务校验阶段顺序、读数范围与容差，记录结果并在所有阶段完成后生成偏差摘要。
func (e *Engine) RecordMeasurement(in RecordMeasurementInput) (RecordMeasurementResult, error) {
	validated, err := domain.MeasurementInput{
		PhaseIndex: in.PhaseIndex,
		Reading:    in.Reading,
		Operator:   in.Operator,
	}.Validate()
	if err != nil {
		return RecordMeasurementResult{}, err
	}
	run, err := e.store.Runs().Get(in.RunID)
	if err != nil {
		return RecordMeasurementResult{}, err
	}
	if !run.Status.CanRecord() {
		return RecordMeasurementResult{}, domain.NewError(domain.CodeRunNotRunning, "run is not accepting measurements")
	}
	phase, ok := run.Protocol.PhaseAt(validated.PhaseIndex)
	if !ok {
		return RecordMeasurementResult{}, domain.NewError(domain.CodePhaseUnknown, "phase index out of range")
	}
	// 校验阶段顺序：只能提交下一个未完成阶段或其之前的阶段(已被记录会重复)。
	if err := e.assertPhaseOrder(run, validated.PhaseIndex); err != nil {
		return RecordMeasurementResult{}, err
	}
	// 读数超出协议允许范围时仍保留失败结果供复核，但记录为越界。
	if !phase.Contains(validated.Reading) {
		measurement := domain.RecordMeasurement(
			domain.NewID(domain.MeasurementIDPrefix),
			run.ID, run.DeviceID, phase, validated.Reading, validated.Operator, e.now(),
		)
		if measurement.ShouldHoldPhase() {
			if err := e.store.Measurements().Save(measurement); err != nil {
				return RecordMeasurementResult{}, err
			}
			e.recordEvent(domain.EventMeasurementRecorded, run.ID, run.DeviceID, "held rejected phase "+string(phase.Kind))
		}
		// 越界读数保留阶段占用，返回给调用方以便复核员查看。
		return RecordMeasurementResult{
			Measurement: measurement,
			Run:         run,
			RunComplete: false,
		}, domain.NewError(domain.CodeMeasurementOutOfRange, "reading outside protocol range")
	}
	measurement := domain.RecordMeasurement(
		domain.NewID(domain.MeasurementIDPrefix),
		run.ID, run.DeviceID, phase, validated.Reading, validated.Operator, e.now(),
	)
	if err := e.store.Measurements().Save(measurement); err != nil {
		return RecordMeasurementResult{}, err
	}
	// 首次提交测量时把运行从 planned 转为 running。
	if run.Status == domain.RunPlanned {
		_ = e.store.Runs().Apply(run.ID, func(r *domain.CalibrationRun) error {
			return r.Start(e.now())
		})
		run, _ = e.store.Runs().Get(run.ID)
	}
	e.recordEvent(domain.EventMeasurementRecorded, run.ID, run.DeviceID, "recorded phase "+string(phase.Kind))
	complete := run.IsComplete(e.store.Measurements().ForRun(run.ID))
	summary := domain.BuildSummary(run, e.store.Measurements().ForRun(run.ID), e.now())
	result := RecordMeasurementResult{
		Measurement: measurement,
		Run:         run,
		Summary:     summary,
		RunComplete: complete,
	}
	if complete {
		_ = e.store.Runs().Apply(run.ID, func(r *domain.CalibrationRun) error {
			r.MarkAwaitingReview(e.now())
			return nil
		})
		run, _ = e.store.Runs().Get(run.ID)
		result.Run = run
		result.AwaitingReview = true
		e.recordEvent(domain.EventRunAwaitingReview, run.ID, run.DeviceID, "run ready for review")
	}
	return result, nil
}

// assertPhaseOrder 校验提交的阶段是否为下一个应当完成的阶段。
// 阶段必须按协议定义的次序完成，跳过未完成阶段会被拒绝。
func (e *Engine) assertPhaseOrder(run domain.CalibrationRun, phaseIndex int) error {
	if e.PhaseReserved(run.ID, phaseIndex) {
		return domain.NewError(domain.CodeMeasurementDuplicate, "phase already reserved")
	}
	measurements := e.store.Measurements().ForRun(run.ID)
	next := run.NextPhaseIndex(measurements)
	if next < 0 {
		return domain.NewError(domain.CodeConflict, "all phases already recorded")
	}
	if phaseIndex != next {
		return domain.WrapError(domain.CodePhaseInvalidSequence, "expected next phase", ErrPhaseInvalidSequence)
	}
	return nil
}

// ErrPhaseInvalidSequence 是阶段顺序不合法时的可比较错误，便于测试断言。
var ErrPhaseInvalidSequence = domain.ErrPhaseInvalidSequence
