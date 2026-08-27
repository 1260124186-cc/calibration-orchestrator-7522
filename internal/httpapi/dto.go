package httpapi

import (
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

// DeviceDTO 是设备对外的 JSON 视图。
type DeviceDTO struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Capability string    `json:"capability"`
	Tags       []string  `json:"tags"`
	Status     string    `json:"status"`
	Notes      string    `json:"notes,omitempty"`
	Registered time.Time `json:"registered"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// fromDevice 将领域设备转为 DTO。
func fromDevice(d domain.Device) DeviceDTO {
	tags := d.Tags
	if tags == nil {
		tags = []string{}
	}
	return DeviceDTO{
		ID:         d.ID,
		Name:       d.Name,
		Capability: d.Capability,
		Tags:       tags,
		Status:     string(d.Status),
		Notes:      d.Notes,
		Registered: d.Registered,
		UpdatedAt:  d.UpdatedAt,
	}
}

// CreateDeviceRequest 是登记设备的请求体。
type CreateDeviceRequest struct {
	Name       string   `json:"name"`
	Capability string   `json:"capability"`
	Tags       []string `json:"tags"`
	Notes      string   `json:"notes"`
}

// RunDTO 是校准运行对外的 JSON 视图。
type RunDTO struct {
	ID         string      `json:"id"`
	DeviceID   string      `json:"device_id"`
	DeviceName string      `json:"device_name"`
	Capability string      `json:"capability"`
	Protocol   ProtocolDTO `json:"protocol"`
	Status     string      `json:"status"`
	Operator   string      `json:"operator,omitempty"`
	Started    *time.Time  `json:"started,omitempty"`
	Finished   *time.Time  `json:"finished,omitempty"`
	Reviewed   *time.Time  `json:"reviewed,omitempty"`
	Created    time.Time   `json:"created"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// ProtocolDTO 是协议对外的 JSON 视图。
type ProtocolDTO struct {
	Name       string     `json:"name"`
	Capability string     `json:"capability"`
	Unit       string     `json:"unit"`
	Phases     []PhaseDTO `json:"phases"`
}

// PhaseDTO 是阶段对外的 JSON 视图。
type PhaseDTO struct {
	Index     int     `json:"index"`
	Kind      string  `json:"kind"`
	Expected  float64 `json:"expected"`
	Tolerance float64 `json:"tolerance"`
	Lower     float64 `json:"lower"`
	Upper     float64 `json:"upper"`
	Unit      string  `json:"unit"`
}

// fromRun 将领域运行转为 DTO。
func fromRun(r domain.CalibrationRun) RunDTO {
	phases := make([]PhaseDTO, 0, len(r.Protocol.Phases))
	for _, p := range r.Protocol.Phases {
		phases = append(phases, PhaseDTO{
			Index:     p.Index,
			Kind:      string(p.Kind),
			Expected:  p.Expected,
			Tolerance: p.Tolerance,
			Lower:     p.Lower,
			Upper:     p.Upper,
			Unit:      p.Unit,
		})
	}
	dto := RunDTO{
		ID:         r.ID,
		DeviceID:   r.DeviceID,
		DeviceName: r.DeviceName,
		Capability: r.Capability,
		Protocol: ProtocolDTO{
			Name:       r.Protocol.Name,
			Capability: r.Protocol.Capability,
			Unit:       r.Protocol.Unit,
			Phases:     phases,
		},
		Status:    string(r.Status),
		Operator:  r.Operator,
		Created:   r.Created,
		UpdatedAt: r.UpdatedAt,
	}
	if !r.Started.IsZero() {
		dto.Started = &r.Started
	}
	if !r.Finished.IsZero() {
		dto.Finished = &r.Finished
	}
	if !r.Reviewed.IsZero() {
		dto.Reviewed = &r.Reviewed
	}
	return dto
}

// CreateRunRequest 是创建运行的请求体。
type CreateRunRequest struct {
	DeviceID     string                   `json:"device_id"`
	ProtocolName string                   `json:"protocol_name"`
	Operator     string                   `json:"operator"`
	Protocol     *domain.NewProtocolInput `json:"protocol,omitempty"`
}

// MeasurementDTO 是测量记录对外的 JSON 视图。
type MeasurementDTO struct {
	ID         string    `json:"id"`
	RunID      string    `json:"run_id"`
	PhaseIndex int       `json:"phase_index"`
	PhaseKind  string    `json:"phase_kind"`
	Reading    float64   `json:"reading"`
	Expected   float64   `json:"expected"`
	Deviation  float64   `json:"deviation"`
	Tolerance  float64   `json:"tolerance"`
	Unit       string    `json:"unit"`
	Status     string    `json:"status"`
	Verdict    string    `json:"verdict"`
	Operator   string    `json:"operator"`
	Recorded   time.Time `json:"recorded"`
}

// fromMeasurement 将领域测量转为 DTO。
func fromMeasurement(m domain.Measurement) MeasurementDTO {
	return MeasurementDTO{
		ID:         m.ID,
		RunID:      m.RunID,
		PhaseIndex: m.PhaseIndex,
		PhaseKind:  string(m.PhaseKind),
		Reading:    m.Reading,
		Expected:   m.Expected,
		Deviation:  m.Deviation,
		Tolerance:  m.Tolerance,
		Unit:       m.Unit,
		Status:     string(m.Status),
		Verdict:    string(m.Verdict),
		Operator:   m.Operator,
		Recorded:   m.Recorded,
	}
}

// RecordMeasurementRequest 是提交阶段读数的请求体。
type RecordMeasurementRequest struct {
	PhaseIndex int     `json:"phase_index"`
	Reading    float64 `json:"reading"`
	Operator   string  `json:"operator"`
}

// ReviewRunRequest 是提交复核结论的请求体。
type ReviewRunRequest struct {
	Decision string `json:"decision"`
	Reviewer string `json:"reviewer"`
	Comment  string `json:"comment"`
}
