package store

import (
	"sync"
	"testing"
	"time"

	"example.com/calibration-orchestrator/internal/domain"
)

func TestConcurrentReviewSavePreservesEveryDecision(t *testing.T) {
	const workers = 128
	repository := New().Reviews()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			err := repository.Save(domain.Review{
				ID: "review-" + itoa(i), RunID: "run-" + itoa(i), Decision: domain.ReviewAccept,
				Outcome: domain.OutcomeApproved, Reviewer: "qa", Created: time.Unix(0, int64(i)),
			})
			if err != nil {
				t.Errorf("save review %d: %v", i, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if got := len(repository.List()); got != workers {
		t.Fatalf("stored reviews = %d, want %d", got, workers)
	}
}
