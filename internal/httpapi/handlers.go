package httpapi

import (
	"net/http"
	"strings"

	"example.com/calibration-orchestrator/internal/domain"
	"example.com/calibration-orchestrator/internal/engine"
)

// Handlers 聚合所有 HTTP 处理函数，共享同一引擎实例。
type Handlers struct {
	engine *engine.Engine
}

// NewHandlers 构造处理器集合。
func NewHandlers(eng *engine.Engine) *Handlers {
	return &Handlers{engine: eng}
}

// Healthz 返回服务存活状态，固定返回 ok。
func (h *Handlers) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ListDevices 返回全部设备。
func (h *Handlers) ListDevices(w http.ResponseWriter, r *http.Request) {
	devices := h.engine.ListDevices()
	out := make([]DeviceDTO, 0, len(devices))
	for _, d := range devices {
		out = append(out, fromDevice(d))
	}
	RespondOK(w, out)
}

// CreateDevice 登记一台新设备。
func (h *Handlers) CreateDevice(w http.ResponseWriter, r *http.Request) {
	var req CreateDeviceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	device, err := h.engine.RegisterDevice(engine.RegisterDeviceInput{
		Name:       req.Name,
		Capability: req.Capability,
		Tags:       req.Tags,
		Notes:      req.Notes,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	RespondCreated(w, fromDevice(device))
}

// GetDevice 返回单台设备详情，并附带其运行列表。
func (h *Handlers) GetDevice(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	device, err := h.engine.Store().Devices().Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	runs, _ := h.engine.DeviceRuns(id)
	runDTOs := make([]RunDTO, 0, len(runs))
	for _, run := range runs {
		runDTOs = append(runDTOs, fromRun(run))
	}
	RespondOK(w, map[string]any{
		"device": fromDevice(device),
		"runs":   runDTOs,
	})
}

// ListRuns 返回全部运行。
func (h *Handlers) ListRuns(w http.ResponseWriter, r *http.Request) {
	runs := h.engine.ListRuns()
	out := make([]RunDTO, 0, len(runs))
	for _, run := range runs {
		out = append(out, fromRun(run))
	}
	RespondOK(w, out)
}

// CreateRun 创建一条待开始的校准运行。
func (h *Handlers) CreateRun(w http.ResponseWriter, r *http.Request) {
	var req CreateRunRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	run, err := h.engine.ScheduleRun(engine.ScheduleRunInput{
		DeviceID:     req.DeviceID,
		ProtocolName: req.ProtocolName,
		Operator:     req.Operator,
		Protocol:     req.Protocol,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	RespondCreated(w, fromRun(run))
}

// GetRun 返回单次运行详情，附带已记录的测量。
func (h *Handlers) GetRun(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	run, err := h.engine.Store().Runs().Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	measurements := h.engine.Store().Measurements().ForRun(id)
	measurementDTOs := make([]MeasurementDTO, 0, len(measurements))
	for _, m := range measurements {
		measurementDTOs = append(measurementDTOs, fromMeasurement(m))
	}
	RespondOK(w, map[string]any{
		"run":          fromRun(run),
		"measurements": measurementDTOs,
	})
}

// RecordMeasurement 提交一次阶段读数。
func (h *Handlers) RecordMeasurement(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	var req RecordMeasurementRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.engine.RecordMeasurement(engine.RecordMeasurementInput{
		RunID:      id,
		PhaseIndex: req.PhaseIndex,
		Reading:    req.Reading,
		Operator:   req.Operator,
	})
	if err != nil {
		// 越界读数仍返回测量信息以便复核，但状态码为 400。
		if domain.AsCode(err) == domain.CodeMeasurementOutOfRange {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"measurement": fromMeasurement(result.Measurement),
				"run":         fromRun(result.Run),
				"error":       err.Error(),
				"code":        string(domain.CodeMeasurementOutOfRange),
			})
			return
		}
		writeError(w, err)
		return
	}
	RespondOK(w, map[string]any{
		"measurement":     fromMeasurement(result.Measurement),
		"run":             fromRun(result.Run),
		"summary":         result.Summary,
		"run_complete":    result.RunComplete,
		"awaiting_review": result.AwaitingReview,
	})
}

// ReviewRun 提交一次复核结论。
func (h *Handlers) ReviewRun(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	var req ReviewRunRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	result, err := h.engine.ReviewRun(engine.ReviewRunInput{
		RunID:    id,
		Decision: domain.ReviewDecision(strings.ToLower(req.Decision)),
		Reviewer: req.Reviewer,
		Comment:  req.Comment,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	RespondOK(w, map[string]any{
		"run":     fromRun(result.Run),
		"review":  result.Review,
		"summary": result.Summary,
		"device":  fromDevice(result.Device),
	})
}

// RunSummary 返回某次运行的偏差摘要。
func (h *Handlers) RunSummary(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	summary, err := h.engine.RunSummary(id)
	if err != nil {
		writeError(w, err)
		return
	}
	RespondOK(w, summary)
}

// RunTimeline 返回某次运行的时间线事件。
func (h *Handlers) RunTimeline(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	events, err := h.engine.RunTimeline(id)
	if err != nil {
		writeError(w, err)
		return
	}
	RespondOK(w, events)
}

// LatestEvents 返回最近若干条时间线事件。
func (h *Handlers) LatestEvents(w http.ResponseWriter, r *http.Request) {
	n := queryInt(r, "limit", 20)
	if n <= 0 {
		n = 20
	}
	RespondOK(w, h.engine.LatestEvents(n))
}
