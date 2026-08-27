package domain

import "errors"

// Code 描述可被 HTTP 层识别的错误类别。
type Code string

// 预定义错误码集中声明，避免在多处散落字符串字面量。
const (
	CodeUnknown               Code = "unknown"
	CodeDeviceNotFound        Code = "device_not_found"
	CodeDeviceNotCalibratable Code = "device_not_calibratable"
	CodeDeviceRetired         Code = "device_retired"
	CodeDeviceRestricted      Code = "device_restricted"
	CodeRunNotFound           Code = "run_not_found"
	CodeRunNotPlanned         Code = "run_not_planned"
	CodeRunNotRunning         Code = "run_not_running"
	CodeRunNotAwaitingReview  Code = "run_not_awaiting_review"
	CodeRunAlreadyActive      Code = "run_already_active"
	CodeProtocolEmpty         Code = "protocol_empty"
	CodePhaseUnknown          Code = "phase_unknown"
	CodePhaseInvalidSequence  Code = "phase_invalid_sequence"
	CodeMeasurementOutOfRange Code = "measurement_out_of_range"
	CodeMeasurementDuplicate  Code = "measurement_duplicate"
	CodeReviewInvalid         Code = "review_invalid_decision"
	CodeValidation            Code = "validation"
	CodeConflict              Code = "conflict"
)

// Error 携带可被 API 层翻译的错误码与可读说明。
type Error struct {
	Code    Code
	Message string
	Wrapped error
}

func (e *Error) Error() string {
	if e.Wrapped != nil {
		return e.Message + ": " + e.Wrapped.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Wrapped }

// NewError 构造一个领域错误。
func NewError(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// WrapError 在已有错误之上包装领域错误码。
func WrapError(code Code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Wrapped: err}
}

// AsCode 从任意 error 中提取领域错误码，无法识别时返回 CodeUnknown。
func AsCode(err error) Code {
	if err == nil {
		return CodeUnknown
	}
	var de *Error
	if errors.As(err, &de) {
		return de.Code
	}
	return CodeUnknown
}

// 常用哨兵错误，便于在业务逻辑中直接比较。
var (
	ErrDeviceNotFound       = NewError(CodeDeviceNotFound, "device not found")
	ErrRunNotFound          = NewError(CodeRunNotFound, "run not found")
	ErrProtocolEmpty        = NewError(CodeProtocolEmpty, "protocol has no phases")
	ErrPhaseInvalidSequence = NewError(CodePhaseInvalidSequence, "phase submitted in an invalid sequence")
	ErrReviewAlreadyDecided = NewError(CodeConflict, "review already decided")
)
