package store

import (
	"sort"
	"sync"

	"example.com/calibration-orchestrator/internal/domain"
)

// ReviewRepository 是复核记录的并发安全内存仓储。
type ReviewRepository struct {
	mu    *sync.RWMutex
	byID  map[string]domain.Review
	byRun map[string]string
}

func newReviewRepository(mu *sync.RWMutex) *ReviewRepository {
	return &ReviewRepository{
		mu:    mu,
		byID:  make(map[string]domain.Review),
		byRun: make(map[string]string),
	}
}

// Save 写入一条复核记录；若该运行已存在复核则返回冲突错误。
func (r *ReviewRepository) Save(review domain.Review) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.saveLocked(review)
}

// saveLocked 是 Save 的无锁版本，调用方须已持有写锁。
func (r *ReviewRepository) saveLocked(review domain.Review) error {
	if _, exists := r.byRun[review.RunID]; exists {
		return domain.ErrReviewAlreadyDecided
	}
	r.byID[review.ID] = review
	r.byRun[review.RunID] = review.ID
	return nil
}

// ForRun 返回某次运行的复核记录；未复核时返回 ok=false。
func (r *ReviewRepository) ForRun(runID string) (domain.Review, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if runID == "" {
		return domain.Review{}, false
	}
	id := r.byRun[runID]
	review, exists := r.byID[id]
	return review, exists
}

// Get 按标识符返回复核记录。
func (r *ReviewRepository) Get(id string) (domain.Review, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	review, ok := r.byID[id]
	return review, ok
}

// List 返回全部复核记录，按创建时间排序由调用方负责。
func (r *ReviewRepository) List() []domain.Review {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.byID))
	for id := range r.byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]domain.Review, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.byID[id])
	}
	return out
}

// HasReview 报告某次运行是否已完成复核。
func (r *ReviewRepository) HasReview(runID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.byRun[runID]
	return exists
}
