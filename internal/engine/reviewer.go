package engine

import (
	"example.com/calibration-orchestrator/internal/domain"
)

// ReviewRunInput 是提交复核结论时的入参。
type ReviewRunInput struct {
	RunID    string
	Decision domain.ReviewDecision
	Reviewer string
	Comment  string
}

// ReviewRunResult 汇总一次复核的副作用。
type ReviewRunResult struct {
	Run     domain.CalibrationRun
	Review  domain.Review
	Summary domain.DeviationSummary
	Device  domain.Device
}

// ReviewRun 接受或拒绝待复核运行。
// 服务依据测量摘要、设备状态和复核意见更新运行与设备可用性。
// 接受合格运行会让设备恢复可用，拒绝或发现偏差会阻止设备被安排到新的运行。
func (e *Engine) ReviewRun(in ReviewRunInput) (ReviewRunResult, error) {
	validated, err := domain.NewRunReviewInput{
		Decision: in.Decision,
		Reviewer: in.Reviewer,
		Comment:  in.Comment,
	}.Validate()
	if err != nil {
		return ReviewRunResult{}, err
	}
	run, err := e.store.Runs().Get(in.RunID)
	if err != nil {
		return ReviewRunResult{}, err
	}
	if !run.Status.CanReview() {
		return ReviewRunResult{}, domain.NewError(domain.CodeRunNotAwaitingReview, "run is not awaiting review")
	}
	if e.store.Reviews().HasReview(run.ID) {
		return ReviewRunResult{}, domain.ErrReviewAlreadyDecided
	}
	device, err := e.store.Devices().Get(run.DeviceID)
	if err != nil {
		return ReviewRunResult{}, err
	}
	measurements := e.store.Measurements().ForRun(run.ID)
	if !run.IsComplete(measurements) {
		return ReviewRunResult{}, domain.NewError(domain.CodeRunNotAwaitingReview, "run has incomplete phases")
	}
	impact := domain.DecideDeviceImpact(device, run, validated.Decision, measurements)
	review := domain.ComposeReview(
		domain.NewID(domain.ReviewIDPrefix),
		run.ID,
		validated,
		impact,
		e.now(),
	)
	if err := e.store.Reviews().Save(review); err != nil {
		return ReviewRunResult{}, err
	}
	// 更新运行终态与设备可用性。
	now := e.now()
	_ = e.store.Runs().Apply(run.ID, func(r *domain.CalibrationRun) error {
		if validated.Decision == domain.ReviewAccept {
			r.Approve(now)
		} else {
			r.Reject(now)
		}
		return nil
	})
	_ = e.store.Devices().Apply(device.ID, func(d *domain.Device) error {
		d.Status = impact.NextStatus
		d.UpdatedAt = now
		return nil
	})
	run, _ = e.store.Runs().Get(run.ID)
	device, _ = e.store.Devices().Get(device.ID)
	summary := domain.BuildSummary(run, measurements, now)
	e.recordEvent(domain.EventRunReviewed, run.ID, device.ID, "reviewed as "+string(review.Outcome))
	if impact.Restrict {
		e.recordEvent(domain.EventDeviceRestricted, run.ID, device.ID, impact.Reason)
	} else {
		e.recordEvent(domain.EventDeviceRestored, run.ID, device.ID, impact.Reason)
	}
	return ReviewRunResult{
		Run:     run,
		Review:  review,
		Summary: summary,
		Device:  device,
	}, nil
}

// CancelRun 取消一条尚未进入待复核的运行。
// 取消后设备恢复到 ready，以便重新调度。
func (e *Engine) CancelRun(runID string) (domain.CalibrationRun, error) {
	run, err := e.store.Runs().Get(runID)
	if err != nil {
		return domain.CalibrationRun{}, err
	}
	now := e.now()
	if err := e.store.Runs().Apply(runID, func(r *domain.CalibrationRun) error {
		return r.Cancel(now)
	}); err != nil {
		return domain.CalibrationRun{}, err
	}
	_ = e.store.Devices().Apply(run.DeviceID, func(d *domain.Device) error {
		if d.Status == domain.DeviceCalibrating {
			d.Status = domain.DeviceReady
			d.UpdatedAt = now
		}
		return nil
	})
	run, _ = e.store.Runs().Get(runID)
	e.recordEvent(domain.EventRunCancelled, run.ID, run.DeviceID, "run cancelled")
	return run, nil
}

// RetireDevice 将设备置为退役，阻止后续任何调度。
func (e *Engine) RetireDevice(deviceID string) (domain.Device, error) {
	now := e.now()
	err := e.store.Devices().Apply(deviceID, func(d *domain.Device) error {
		d.Status = domain.DeviceRetired
		d.UpdatedAt = now
		return nil
	})
	if err != nil {
		return domain.Device{}, err
	}
	device, _ := e.store.Devices().Get(deviceID)
	e.recordEvent(domain.EventDeviceRetired, "", device.ID, "device retired")
	return device, nil
}
