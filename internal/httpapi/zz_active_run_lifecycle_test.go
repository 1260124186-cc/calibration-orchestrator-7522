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

func lifecycleRouter() http.Handler {
	return NewRouter(NewHandlers(engine.New(store.New(), nil, nil)))
}

func lifecycleDevice(t *testing.T, router http.Handler) DeviceDTO {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/devices", bytes.NewBufferString(`{"name":"lifecycle-device","capability":"thermal"}`)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create device = %d: %s", recorder.Code, recorder.Body.String())
	}
	var device DeviceDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &device); err != nil {
		t.Fatal(err)
	}
	return device
}

func lifecycleRun(t *testing.T, router http.Handler, deviceID string) RunDTO {
	t.Helper()
	recorder := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"device_id":"` + deviceID + `","protocol_name":"thermal-zero-span","operator":"operator"}`)
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs", body))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create run = %d: %s", recorder.Code, recorder.Body.String())
	}
	var run RunDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &run); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestPlannedRunKeepsDeviceExclusive(t *testing.T) {
	router := lifecycleRouter()
	device := lifecycleDevice(t, router)
	lifecycleRun(t, router, device.ID)
	recorder := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"device_id":"` + device.ID + `","protocol_name":"thermal-zero-span","operator":"operator"}`)
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs", body))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("planned run allowed a second schedule: %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestRunningRunKeepsDeviceExclusive(t *testing.T) {
	router := lifecycleRouter()
	device := lifecycleDevice(t, router)
	run := lifecycleRun(t, router, device.ID)
	recordMeasurement := httptest.NewRecorder()
	measurement := bytes.NewBufferString(`{"phase_index":0,"reading":0,"operator":"operator"}`)
	// Thermal zero's expected reading is zero, so the run enters the running state.
	router.ServeHTTP(recordMeasurement, httptest.NewRequest(http.MethodPost, "/runs/"+run.ID+"/measurements", measurement))
	if recordMeasurement.Code != http.StatusOK {
		t.Fatalf("record measurement = %d: %s", recordMeasurement.Code, recordMeasurement.Body.String())
	}
	recorder := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"device_id":"` + device.ID + `","protocol_name":"thermal-zero-span","operator":"operator"}`)
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs", body))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("running run allowed a second schedule: %d: %s", recorder.Code, recorder.Body.String())
	}
}
