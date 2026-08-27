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

func TestRejectedReadingDoesNotBlockCorrectedRetry(t *testing.T) {
	router := NewRouter(NewHandlers(engine.New(store.New(), nil, nil)))
	run := createMeasurementRetryRun(t, router, "retry-source")
	first := submitMeasurementRetryRequest(t, router, run.ID, 0, 5)
	if first.Code != http.StatusBadRequest {
		t.Fatalf("out-of-range status = %d, want 400", first.Code)
	}
	second := submitMeasurementRetryRequest(t, router, run.ID, 0, 0)
	if second.Code != http.StatusOK {
		t.Fatalf("corrected retry status = %d, body = %s; rejected reading must not reserve the phase", second.Code, second.Body.String())
	}
}

func createMeasurementRetryRun(t *testing.T, router http.Handler, name string) RunDTO {
	t.Helper()
	deviceRecorder := httptest.NewRecorder()
	router.ServeHTTP(deviceRecorder, httptest.NewRequest(http.MethodPost, "/devices", bytes.NewBufferString(`{"name":"`+name+`","capability":"thermal"}`)))
	if deviceRecorder.Code != http.StatusCreated {
		t.Fatalf("create device status = %d, body = %s", deviceRecorder.Code, deviceRecorder.Body.String())
	}
	var device DeviceDTO
	if err := json.Unmarshal(deviceRecorder.Body.Bytes(), &device); err != nil {
		t.Fatalf("decode device: %v", err)
	}
	runRecorder := httptest.NewRecorder()
	router.ServeHTTP(runRecorder, httptest.NewRequest(http.MethodPost, "/runs", bytes.NewBufferString(`{"device_id":"`+device.ID+`","protocol_name":"thermal-zero-span","operator":"qa"}`)))
	if runRecorder.Code != http.StatusCreated {
		t.Fatalf("create run status = %d, body = %s", runRecorder.Code, runRecorder.Body.String())
	}
	var run RunDTO
	if err := json.Unmarshal(runRecorder.Body.Bytes(), &run); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	return run
}

func submitMeasurementRetryRequest(t *testing.T, router http.Handler, runID string, phase int, reading float64) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(RecordMeasurementRequest{PhaseIndex: phase, Reading: reading, Operator: "qa"})
	if err != nil {
		t.Fatalf("marshal measurement: %v", err)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs/"+runID+"/measurements", bytes.NewReader(body)))
	return recorder
}
