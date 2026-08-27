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
// 整个复核流程在单一写锁下原子完成，保证运行终态、设备状态、复核记录
// 与审计事件要么全部可见，要么全部不变，杜绝并发复核时的错位。
func (e *Engine) ReviewRun(in ReviewRunInput) (ReviewRunResult, error) {
	validated, err := domain.NewRunReviewInput{
		Decision: in.Decision,
		Reviewer: in.Reviewer,
		Comment:  in.Comment,
	}.Validate()
	if err != nil {
		return ReviewRunResult{}, err
	}

	var result ReviewRunResult
	var reviewErr error

	e.store.WithWriteLock(func() {
		txn := e.store.Txn()

		run, err := txn.Run(in.RunID)
		if err != nil {
			reviewErr = err
			return
		}
		if !run.Status.CanReview() {
			reviewErr = domain.NewError(domain.CodeRunNotAwaitingReview, "run is not awaiting review")
			return
		}
		if txn.HasReview(run.ID) {
			reviewErr = domain.ErrReviewAlreadyDecided
			return
		}
		device, err := txn.Device(run.DeviceID)
		if err != nil {
			reviewErr = err
			return
		}
		measurements := txn.MeasurementsForRun(run.ID)
		if !run.IsComplete(measurements) {
			reviewErr = domain.NewError(domain.CodeRunNotAwaitingReview, "run has incomplete phases")
			return
		}

		now := e.now()
		impact := domain.DecideDeviceImpact(device, run, validated.Decision, measurements)
		review := domain.ComposeReview(
			domain.NewID(domain.ReviewIDPrefix),
			run.ID,
			validated,
			impact,
			now,
		)

		// 1. 保存复核记录（内部包含唯一性检查，与上面 HasReview 形成原子 TOCTOU 屏障）。
		if err := txn.SaveReview(review); err != nil {
			reviewErr = err
			return
		}

		// 2. 更新运行终态。
		if err := txn.ApplyRun(run.ID, func(r *domain.CalibrationRun) error {
			if validated.Decision == domain.ReviewAccept {
				r.Approve(now)
			} else {
				r.Reject(now)
			}
			return nil
		}); err != nil {
			reviewErr = err
			return
		}

		// 3. 更新设备可用性。
		if err := txn.ApplyDevice(device.ID, func(d *domain.Device) error {
			d.Status = impact.NextStatus
			d.UpdatedAt = now
			return nil
		}); err != nil {
			reviewErr = err
			return
		}

		// 4. 在同一把锁内重新读取最新状态，确保返回给调用方的
		//    运行与设备已反映本次复核副作用。
		run, _ = txn.Run(run.ID)
		device, _ = txn.Device(device.ID)
		summary := domain.BuildSummary(run, measurements, now)

		// 5. 记录审计事件，仍在同一把写锁内，保证不会出现
		//    “状态已变但审计缺失”的中间态。
		txn.AppendEvent(domain.NewEvent(
			domain.NewID("evt"),
			domain.EventRunReviewed, run.ID, device.ID,
			"reviewed as "+string(review.Outcome), now,
		))
		if impact.Restrict {
			txn.AppendEvent(domain.NewEvent(
				domain.NewID("evt"),
				domain.EventDeviceRestricted, run.ID, device.ID,
				impact.Reason, now,
			))
		} else {
			txn.AppendEvent(domain.NewEvent(
				domain.NewID("evt"),
				domain.EventDeviceRestored, run.ID, device.ID,
				impact.Reason, now,
			))
		}

		result = ReviewRunResult{
			Run:     run,
			Review:  review,
			Summary: summary,
			Device:  device,
		}
	})

	if reviewErr != nil {
		return ReviewRunResult{}, reviewErr
	}
	return result, nil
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
