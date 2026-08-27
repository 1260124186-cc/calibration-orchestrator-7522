package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"example.com/calibration-orchestrator/internal/domain"
	"example.com/calibration-orchestrator/internal/engine"
	"example.com/calibration-orchestrator/internal/store"
)

func TestConcurrentReviewsKeepRunsAndDevicesConsistent(t *testing.T) {
	const workers = 48
	router := NewRouter(NewHandlers(engine.New(store.New(), nil, nil)))
	runs := make([]RunDTO, 0, workers)
	for i := 0; i < workers; i++ {
		device := reviewDevice(t, router, fmt.Sprintf("review-device-%03d", i))
		run := reviewRun(t, router, device.ID)
		for _, phase := range run.Protocol.Phases {
			reviewMeasurement(t, router, run.ID, phase.Index, phase.Expected)
		}
		runs = append(runs, run)
	}
	start := make(chan struct{})
	statuses := make(chan int, workers)
	var wg sync.WaitGroup
	for _, run := range runs {
		wg.Add(1)
		go func(runID string) {
			defer wg.Done()
			<-start
			body := bytes.NewBufferString(`{"decision":"accept","reviewer":"parallel-reviewer"}`)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs/"+runID+"/review", body))
			statuses <- recorder.Code
		}(run.ID)
	}
	close(start)
	wg.Wait()
	close(statuses)
	for status := range statuses {
		if status != http.StatusOK {
			t.Fatalf("review status = %d, want %d", status, http.StatusOK)
		}
	}
	for _, run := range runs {
		check := httptest.NewRecorder()
		router.ServeHTTP(check, httptest.NewRequest(http.MethodGet, "/runs/"+run.ID, nil))
		if check.Code != http.StatusOK {
			t.Fatalf("get run status = %d", check.Code)
		}
		var response struct {
			Run RunDTO `json:"run"`
		}
		if err := json.Unmarshal(check.Body.Bytes(), &response); err != nil {
			t.Fatalf("decode run: %v", err)
		}
		if response.Run.Status != string(domain.RunApproved) {
			t.Fatalf("run %s status = %s, want approved", run.ID, response.Run.Status)
		}
	}
}

func reviewDevice(t *testing.T, router http.Handler, name string) DeviceDTO {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/devices", bytes.NewBufferString(`{"name":"`+name+`","capability":"thermal"}`)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create device = %d", recorder.Code)
	}
	var device DeviceDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &device); err != nil {
		t.Fatalf("decode device: %v", err)
	}
	return device
}

func reviewRun(t *testing.T, router http.Handler, deviceID string) RunDTO {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs", bytes.NewBufferString(`{"device_id":"`+deviceID+`","protocol_name":"thermal-zero-span","operator":"qa"}`)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create run = %d", recorder.Code)
	}
	var run RunDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &run); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	return run
}

func reviewMeasurement(t *testing.T, router http.Handler, runID string, phase int, reading float64) {
	t.Helper()
	body := fmt.Sprintf(`{"phase_index":%d,"reading":%g,"operator":"qa"}`, phase, reading)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/runs/"+runID+"/measurements", bytes.NewBufferString(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("record measurement = %d: %s", recorder.Code, recorder.Body.String())
	}
}
