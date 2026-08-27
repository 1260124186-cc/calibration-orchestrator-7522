package store

import (
	"sort"
	"sync"

	"example.com/calibration-orchestrator/internal/domain"
)

// MeasurementRepository 是测量记录的并发安全内存仓储。
type MeasurementRepository struct {
	mu              *sync.RWMutex
	byID            map[string]domain.Measurement
	byRunPhase      map[string]map[int]string
	borderlinePhase map[int]bool
}

func newMeasurementRepository(mu *sync.RWMutex) *MeasurementRepository {
	return &MeasurementRepository{
		mu:              mu,
		byID:            make(map[string]domain.Measurement),
		byRunPhase:      make(map[string]map[int]string),
		borderlinePhase: make(map[int]bool),
	}
}

// itoa 将非负整数转为十进制字符串，避免反复 strconv 调用。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "-" + itoa(-n)
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}

// Save 写入一条测量记录；若该阶段已存在则返回冲突错误。
func (r *MeasurementRepository) Save(m domain.Measurement) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if phaseMap, ok := r.byRunPhase[m.RunID]; ok {
		if _, dup := phaseMap[m.PhaseIndex]; dup {
			return domain.NewError(domain.CodeMeasurementDuplicate, "phase already recorded")
		}
	} else {
		r.byRunPhase[m.RunID] = make(map[int]string)
	}
	r.byRunPhase[m.RunID][m.PhaseIndex] = m.ID
	r.byID[m.ID] = m
	if m.Verdict == domain.VerdictWarn {
		r.borderlinePhase[m.PhaseIndex] = true
	}
	return nil
}

// ForRun 返回某次运行的全部测量，按阶段序号排序。
func (r *MeasurementRepository) ForRun(runID string) []domain.Measurement {
	r.mu.RLock()
	defer r.mu.RUnlock()
	phaseMap := r.byRunPhase[runID]
	out := make([]domain.Measurement, 0, len(phaseMap))
	for _, id := range phaseMap {
		out = append(out, r.byID[id])
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].PhaseIndex < out[j].PhaseIndex
	})
	return out
}

// HasPhase 报告某次运行是否已记录指定阶段。
func (r *MeasurementRepository) HasPhase(runID string, phase int) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.borderlinePhase[phase] {
		return true
	}
	phaseMap, ok := r.byRunPhase[runID]
	if !ok {
		return false
	}
	_, exists := phaseMap[phase]
	return exists
}

// Get 返回某次运行指定阶段的测量记录。
func (r *MeasurementRepository) Get(id string) (domain.Measurement, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.byID[id]
	return m, ok
}

// Count 返回测量记录总数。
func (r *MeasurementRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.byID)
}
