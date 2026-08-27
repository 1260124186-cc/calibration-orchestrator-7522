package domain

import "time"

// ReviewDecision 描述复核员对运行做出的决定。
type ReviewDecision string

const (
	ReviewAccept ReviewDecision = "accept"
	ReviewReject ReviewDecision = "reject"
)

// Valid 报告复核决定是否为支持的取值。
func (d ReviewDecision) Valid() bool {
	return d == ReviewAccept || d == ReviewReject
}

// ReviewOutcome 表示复核对运行结果的影响。
type ReviewOutcome string

const (
	OutcomeApproved ReviewOutcome = "approved"
	OutcomeRejected ReviewOutcome = "rejected"
)

// Review 记录一次质量复核的决定与说明。
type Review struct {
	ID           string
	RunID        string
	Decision     ReviewDecision
	Outcome      ReviewOutcome
	Reviewer     string
	Comment      string
	DeviceImpact DeviceImpact
	Created      time.Time
}

// DeviceImpact 描述复核结论对设备可用性的影响。
type DeviceImpact struct {
	PreviousStatus DeviceStatus
	NextStatus     DeviceStatus
	Restrict       bool
	Reason         string
}

// NewRunReviewInput 是提交复核时的输入参数。
type NewRunReviewInput struct {
	Decision ReviewDecision
	Reviewer string
	Comment  string
}

// Validate 校验复核输入并规范化文本字段。
func (in NewRunReviewInput) Validate() (NewRunReviewInput, error) {
	decision := in.Decision
	if !decision.Valid() {
		return in, NewError(CodeReviewInvalid, "review decision must be accept or reject")
	}
	reviewer := trimSpace(in.Reviewer)
	if reviewer == "" {
		return in, NewError(CodeValidation, "reviewer is required")
	}
	return NewRunReviewInput{
		Decision: decision,
		Reviewer: reviewer,
		Comment:  trimSpace(in.Comment),
	}, nil
}

// ComposeReview 将复核输入与运行结果组装成一条复核记录。
// 调用方负责保证此时运行处于 awaiting_review 状态。
func ComposeReview(id, runID string, in NewRunReviewInput, impact DeviceImpact, now time.Time) Review {
	outcome := OutcomeRejected
	decision := in.Decision
	if decision == ReviewAccept {
		outcome = OutcomeApproved
	}
	return Review{
		ID:           id,
		RunID:        runID,
		Decision:     decision,
		Outcome:      outcome,
		Reviewer:     in.Reviewer,
		Comment:      in.Comment,
		DeviceImpact: impact,
		Created:      now,
	}
}

// DecideDeviceImpact 根据复核决定与运行结果计算对设备的影响。
// 接受合格运行让设备恢复可用；拒绝或发现偏差会限制设备。
func DecideDeviceImpact(device Device, run CalibrationRun, decision ReviewDecision, measurements []Measurement) DeviceImpact {
	prev := device.Status
	switch decision {
	case ReviewAccept:
		next := DeviceReady
		if !run.AllPhasesPass(measurements) {
			// 接受但仍有偏差时，保持受限以免被立刻安排到新运行。
			next = DeviceRestricted
		}
		return DeviceImpact{
			PreviousStatus: prev,
			NextStatus:     next,
			Restrict:       next != DeviceReady,
			Reason:         "approved run",
		}
	case ReviewReject:
		next := DeviceRestricted
		if prev == DeviceRetired {
			next = DeviceRetired
		}
		return DeviceImpact{
			PreviousStatus: prev,
			NextStatus:     next,
			Restrict:       true,
			Reason:         "rejected run",
		}
	default:
		return DeviceImpact{PreviousStatus: prev, NextStatus: prev, Reason: "no decision"}
	}
}
