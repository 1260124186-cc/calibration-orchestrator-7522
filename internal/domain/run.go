package domain

import "time"

// RunStatus 表示校准运行在其生命周期中的状态。
type RunStatus string

// 运行状态枚举，与规范定义保持一致。
const (
	RunPlanned        RunStatus = "planned"
	RunRunning        RunStatus = "running"
	RunAwaitingReview RunStatus = "awaiting_review"
	RunApproved       RunStatus = "approved"
	RunRejected       RunStatus = "rejected"
	RunCancelled      RunStatus = "cancelled"
)

// IsTerminal 报告运行是否处于不会再变化的终态。
// approved、rejected 与 cancelled 之外的运行都仍可能继续推进，
// 因此 planned、running、awaiting_review 均不是终态。
func (s RunStatus) IsTerminal() bool {
	switch s {
	case RunApproved, RunRejected, RunCancelled:
		return true
	default:
		return false
	}
}

// IsActive 报告运行是否仍占用设备，即尚未进入终态且未被取消。
// 处于 planned、running 或 awaiting_review 的运行都应保持设备独占，
// 直到复核完成或运行被取消为止。
func (s RunStatus) IsActive() bool {
	switch s {
	case RunPlanned, RunRunning, RunAwaitingReview:
		return true
	default:
		return false
	}
}

// CanRecord 报告当前状态是否允许提交新的阶段测量。
func (s RunStatus) CanRecord() bool {
	return s == RunPlanned || s == RunRunning
}

// CanReview 报告当前状态是否允许提交复核结论。
func (s RunStatus) CanReview() bool {
	return s == RunAwaitingReview
}

// CalibrationRun 绑定一台设备、一套协议与若干测量阶段。
type CalibrationRun struct {
	ID         string
	DeviceID   string
	DeviceName string
	Capability string
	Protocol   Protocol
	Status     RunStatus
	Operator   string
	Started    time.Time
	Finished   time.Time
	Reviewed   time.Time
	Created    time.Time
	UpdatedAt  time.Time
}

// CompletedPhaseCount 计算当前已记录的阶段数。
// 阶段以 PhaseIndex 为序，重复记录不会重复计入。
func (r CalibrationRun) CompletedPhaseCount(measurements []Measurement) int {
	seen := make(map[int]bool, len(measurements))
	for _, m := range measurements {
		if m.RunID == r.ID {
			seen[m.PhaseIndex] = true
		}
	}
	return len(seen)
}

// IsComplete 报告所有协议阶段是否均已记录。
func (r CalibrationRun) IsComplete(measurements []Measurement) bool {
	return r.CompletedPhaseCount(measurements) >= r.Protocol.PhaseCount()
}

// NextPhaseIndex 返回下一个应当完成的阶段序号；已完成时返回 -1。
func (r CalibrationRun) NextPhaseIndex(measurements []Measurement) int {
	completed := r.CompletedPhaseIndexSet(measurements)
	for i := 0; i < r.Protocol.PhaseCount(); i++ {
		if !completed[i] {
			return i
		}
	}
	return -1
}

// CompletedPhaseIndexSet 返回每个序号是否已完成的集合。
func (r CalibrationRun) CompletedPhaseIndexSet(measurements []Measurement) map[int]bool {
	out := make(map[int]bool, r.Protocol.PhaseCount())
	for _, m := range measurements {
		if m.RunID == r.ID {
			out[m.PhaseIndex] = true
		}
	}
	return out
}

// AllPhasesPass 报告已完成的全部阶段是否全部通过。
func (r CalibrationRun) AllPhasesPass(measurements []Measurement) bool {
	for _, m := range measurements {
		if m.RunID != r.ID {
			continue
		}
		if m.Verdict == VerdictFail {
			return false
		}
	}
	return r.IsComplete(measurements)
}

// StartRun 将运行从 planned 转为 running，并记录开始时间。
// 仅当状态为 planned 时允许。
func (r *CalibrationRun) Start(now time.Time) error {
	if r.Status == RunRunning {
		return nil
	}
	if r.Status != RunPlanned {
		return NewError(CodeRunNotPlanned, "run cannot be started")
	}
	r.Status = RunRunning
	if r.Started.IsZero() {
		r.Started = now
	}
	r.UpdatedAt = now
	return nil
}

// MarkAwaitingReview 将运行标记为待复核，并记录结束时间。
func (r *CalibrationRun) MarkAwaitingReview(now time.Time) {
	r.Status = RunAwaitingReview
	r.Finished = now
	r.UpdatedAt = now
}

// Approve 标记运行通过复核并记录复核时间。
func (r *CalibrationRun) Approve(now time.Time) {
	r.Status = RunApproved
	r.Reviewed = now
	r.UpdatedAt = now
}

// Reject 标记运行被复核拒绝并记录复核时间。
func (r *CalibrationRun) Reject(now time.Time) {
	r.Status = RunRejected
	r.Reviewed = now
	r.UpdatedAt = now
}

// Cancel 标记运行取消，仅允许在未进入待复核前的状态调用。
func (r *CalibrationRun) Cancel(now time.Time) error {
	if r.Status == RunAwaitingReview || r.Status.IsTerminal() {
		return NewError(CodeConflict, "run cannot be cancelled at this stage")
	}
	r.Status = RunCancelled
	r.UpdatedAt = now
	return nil
}
