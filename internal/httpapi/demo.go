package httpapi

import (
	"net/http"

	"example.com/calibration-orchestrator/internal/domain"
	"example.com/calibration-orchestrator/internal/engine"
)

// demoWorkflowResult 是演示流程统一返回结构。
type demoWorkflowResult struct {
	OK        bool                     `json:"ok"`
	Workflow  string                   `json:"workflow"`
	RunStatus string                   `json:"run_status,omitempty"`
	DeviceID  string                   `json:"device_id,omitempty"`
	RunID     string                   `json:"run_id,omitempty"`
	Summary   *domain.DeviationSummary `json:"summary,omitempty"`
	Device    *DeviceDTO               `json:"device,omitempty"`
	Review    *domain.Review           `json:"review,omitempty"`
	Events    []domain.Event           `json:"events,omitempty"`
}

// DemoMeasurementWorkflow 驱动一次完整的测量提交流程。
// 它会登记一台光学设备、创建基于目录协议的运行，并依次提交所有阶段读数，
// 直到运行进入 awaiting_review。该端点用于在单次 HTTP 请求内验证测量流程。
func (h *Handlers) DemoMeasurementWorkflow(w http.ResponseWriter, r *http.Request) {
	device, err := h.engine.RegisterDevice(engine.RegisterDeviceInput{
		Name:       "demo-optical-device",
		Capability: "optical",
		Tags:       []string{"lab", "demo"},
	})
	if err != nil {
		writeError(w, err)
		return
	}
	run, err := h.engine.ScheduleRun(engine.ScheduleRunInput{
		DeviceID:     device.ID,
		ProtocolName: "optical-linearity",
		Operator:     "demo-operator",
	})
	if err != nil {
		writeError(w, err)
		return
	}
	// 依次提交每个阶段的期望值作为读数，保证全部通过。
	for _, phase := range run.Protocol.Phases {
		result, err := h.engine.RecordMeasurement(engine.RecordMeasurementInput{
			RunID:      run.ID,
			PhaseIndex: phase.Index,
			Reading:    phase.Expected,
			Operator:   "demo-operator",
		})
		if err != nil {
			writeError(w, err)
			return
		}
		run = result.Run
	}
	summary, _ := h.engine.RunSummary(run.ID)
	RespondOK(w, demoWorkflowResult{
		OK:        true,
		Workflow:  "record-measurement",
		RunStatus: string(run.Status),
		DeviceID:  device.ID,
		RunID:     run.ID,
		Summary:   &summary,
	})
}

// DemoReviewWorkflow 驱动一次完整的复核流程。
// 它先执行测量流程，再接受该运行，验证设备可用性被恢复。
func (h *Handlers) DemoReviewWorkflow(w http.ResponseWriter, r *http.Request) {
	device, err := h.engine.RegisterDevice(engine.RegisterDeviceInput{
		Name:       "demo-review-device",
		Capability: "thermal",
		Tags:       []string{"lab", "demo"},
	})
	if err != nil {
		writeError(w, err)
		return
	}
	run, err := h.engine.ScheduleRun(engine.ScheduleRunInput{
		DeviceID:     device.ID,
		ProtocolName: "thermal-zero-span",
		Operator:     "demo-operator",
	})
	if err != nil {
		writeError(w, err)
		return
	}
	for _, phase := range run.Protocol.Phases {
		result, err := h.engine.RecordMeasurement(engine.RecordMeasurementInput{
			RunID:      run.ID,
			PhaseIndex: phase.Index,
			Reading:    phase.Expected,
			Operator:   "demo-operator",
		})
		if err != nil {
			writeError(w, err)
			return
		}
		run = result.Run
	}
	reviewResult, err := h.engine.ReviewRun(engine.ReviewRunInput{
		RunID:    run.ID,
		Decision: domain.ReviewAccept,
		Reviewer: "demo-reviewer",
		Comment:  "all phases within tolerance",
	})
	if err != nil {
		writeError(w, err)
		return
	}
	deviceDTO := fromDevice(reviewResult.Device)
	events := h.engine.Store().Timeline().ForRun(run.ID)
	RespondOK(w, demoWorkflowResult{
		OK:        true,
		Workflow:  "review-calibration",
		RunStatus: string(reviewResult.Run.Status),
		DeviceID:  device.ID,
		RunID:     run.ID,
		Summary:   &reviewResult.Summary,
		Device:    &deviceDTO,
		Review:    &reviewResult.Review,
		Events:    events,
	})
}
