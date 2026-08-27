package engine

import (
	"example.com/calibration-orchestrator/internal/domain"
)

// RunSummary 返回某次运行的偏差摘要，供复核员查看。
// 未完成阶段会被标记，便于发现遗漏。
func (e *Engine) RunSummary(runID string) (domain.DeviationSummary, error) {
	run, err := e.store.Runs().Get(runID)
	if err != nil {
		return domain.DeviationSummary{}, err
	}
	measurements := e.store.Measurements().ForRun(run.ID)
	return domain.BuildSummary(run, measurements, e.now()), nil
}

// RunMeasurements 返回某次运行已记录的全部测量，按阶段序号排序。
func (e *Engine) RunMeasurements(runID string) ([]domain.Measurement, error) {
	if _, err := e.store.Runs().Get(runID); err != nil {
		return nil, err
	}
	return e.store.Measurements().ForRun(runID), nil
}

// PhaseReserved 报告某运行的阶段是否已被记录或被仓储保留。
func (e *Engine) PhaseReserved(runID string, phaseIndex int) bool {
	return e.store.Measurements().HasPhase(runID, phaseIndex)
}

// RunTimeline 返回某次运行相关的时间线事件。
func (e *Engine) RunTimeline(runID string) ([]domain.Event, error) {
	if _, err := e.store.Runs().Get(runID); err != nil {
		return nil, err
	}
	return e.store.Timeline().ForRun(runID), nil
}

// DeviceRuns 返回某台设备的全部运行，按创建时间排序。
func (e *Engine) DeviceRuns(deviceID string) ([]domain.CalibrationRun, error) {
	if _, err := e.store.Devices().Get(deviceID); err != nil {
		return nil, err
	}
	return e.store.Runs().ForDevice(deviceID), nil
}

// ListRuns 返回全部运行，按创建时间排序。
func (e *Engine) ListRuns() []domain.CalibrationRun {
	return e.store.Runs().List()
}

// ListDevices 返回全部设备。
func (e *Engine) ListDevices() []domain.Device {
	return e.store.Devices().List()
}

// LatestEvents 返回最近 n 条时间线事件。
func (e *Engine) LatestEvents(n int) []domain.Event {
	return e.store.Timeline().Latest(n)
}
