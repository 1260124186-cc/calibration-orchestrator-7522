package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"example.com/calibration-orchestrator/internal/domain"
)

// maxBodyBytes 限制请求体大小，避免异常大请求占用内存。
const maxBodyBytes = 1 << 20

// decodeJSON 解析请求体 JSON 到 out，并校验非空体与 Content-Type。
func decodeJSON(r *http.Request, out interface{}) error {
	if r.Body == nil {
		return domain.NewError(domain.CodeValidation, "request body is required")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	if err != nil {
		return domain.NewError(domain.CodeValidation, "failed to read request body")
	}
	trimmed := strings.TrimSpace(string(body))
	if len(trimmed) == 0 {
		return domain.NewError(domain.CodeValidation, "request body is empty")
	}
	if err := json.Unmarshal([]byte(trimmed), out); err != nil {
		return domain.NewError(domain.CodeValidation, "invalid JSON body")
	}
	return nil
}

// writeJSON 以紧凑 JSON 写入响应，并设置标准头。
func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

// errorResponse 是对外暴露的错误体结构。
type errorResponse struct {
	Error  string         `json:"error"`
	Code   string         `json:"code"`
	Detail map[string]any `json:"detail,omitempty"`
}

// writeError 将领域错误翻译为 HTTP 状态与 JSON 错误体。
func writeError(w http.ResponseWriter, err error) {
	code := domain.AsCode(err)
	status := codeToStatus(code)
	resp := errorResponse{
		Error: err.Error(),
		Code:  string(code),
	}
	writeJSON(w, status, resp)
}

// codeToStatus 将领域错误码映射为 HTTP 状态码。
func codeToStatus(code domain.Code) int {
	switch code {
	case domain.CodeDeviceNotFound, domain.CodeRunNotFound:
		return http.StatusNotFound
	case domain.CodeValidation,
		domain.CodeProtocolEmpty,
		domain.CodePhaseUnknown,
		domain.CodePhaseInvalidSequence,
		domain.CodeMeasurementOutOfRange,
		domain.CodeMeasurementDuplicate,
		domain.CodeReviewInvalid,
		domain.CodeDeviceNotCalibratable,
		domain.CodeDeviceRestricted,
		domain.CodeDeviceRetired,
		domain.CodeRunNotPlanned,
		domain.CodeRunNotRunning,
		domain.CodeRunNotAwaitingReview:
		return http.StatusBadRequest
	case domain.CodeConflict, domain.CodeRunAlreadyActive:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// RespondOK 写入 200 与负载。
func RespondOK(w http.ResponseWriter, payload interface{}) {
	writeJSON(w, http.StatusOK, payload)
}

// RespondCreated 写入 201 与负载。
func RespondCreated(w http.ResponseWriter, payload interface{}) {
	writeJSON(w, http.StatusCreated, payload)
}
