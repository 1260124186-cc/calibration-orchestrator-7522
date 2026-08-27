package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/calibration-orchestrator/internal/engine"
	"example.com/calibration-orchestrator/internal/store"
)

func TestRunTimelineIncludesRecordedMeasurement(t *testing.T) {
	router := NewRouter(NewHandlers(engine.New(store.New(), nil, nil)))
	device := timelineDevice(t, router, "timeline-own")
	run := timelineRun(t, router, device.ID)
	body, err := json.Marshal(RecordMeasurementRequest{PhaseIndex: 0, Reading: 0, Operator: "qa"})
	if err != nil { t.Fatalf("marshal measurement: %v", err) }
	recorded := httptest.NewRecorder()
	router.ServeHTTP(recorded, httptest.NewRequest(http.MethodPost, "/runs/"+run.ID+"/measurements", bytes.NewReader(body)))
	if recorded.Code != http.StatusOK { t.Fatalf("record status = %d, body = %s", recorded.Code, recorded.Body.String()) }
	timeline := httptest.NewRecorder()
	router.ServeHTTP(timeline, httptest.NewRequest(http.MethodGet, "/runs/"+run.ID+"/timeline", nil))
	if timeline.Code != http.StatusOK { t.Fatalf("timeline status = %d, body = %s", timeline.Code, timeline.Body.String()) }
	var events []struct { Kind string `json:"Kind"` }
	if err := json.Unmarshal(timeline.Body.Bytes(), &events); err != nil { t.Fatalf("decode timeline: %v", err) }
	for _, event := range events { if event.Kind == "measurement_recorded" { return } }
	t.Fatalf("timeline events = %s, want measurement_recorded", timeline.Body.String())
}

func timelineDevice(t *testing.T, router http.Handler, name string) DeviceDTO {
	t.Helper(); recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/devices", bytes.NewBufferString(`{"name":"`+name+`","capability":"thermal"}`)))
	if recorder.Code != http.StatusCreated { t.Fatalf("device status = %d", recorder.Code) }
	var device DeviceDTO; if err := json.Unmarshal(recorder.Body.Bytes(), &device); err != nil { t.Fatalf("decode device: %v", err) }; return device
}

func timelineRun(t *testing.T, router http.Handler, deviceID string) RunDTO {
	t.Helper(); recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs", bytes.NewBufferString(`{"device_id":"`+deviceID+`","protocol_name":"thermal-zero-span","operator":"qa"}`)))
	if recorder.Code != http.StatusCreated { t.Fatalf("run status = %d, body = %s", recorder.Code, recorder.Body.String()) }
	var run RunDTO; if err := json.Unmarshal(recorder.Body.Bytes(), &run); err != nil { t.Fatalf("decode run: %v", err) }; return run
}
