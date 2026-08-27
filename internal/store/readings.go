package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sort"
	"sync"
)

type ReadingRepository struct {
	mu          sync.RWMutex
	byEquipment map[string][]domain.Reading
}

func NewReadingRepository() *ReadingRepository {
	return &ReadingRepository{byEquipment: map[string][]domain.Reading{}}
}
func (r *ReadingRepository) Append(ctx context.Context, reading domain.Reading) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byEquipment[reading.EquipmentID] = append(r.byEquipment[reading.EquipmentID], reading)
	return nil
}
func (r *ReadingRepository) List(ctx context.Context, equipmentID string, limit int) ([]domain.Reading, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := append([]domain.Reading(nil), r.byEquipment[equipmentID]...)
	sort.Slice(items, func(i, j int) bool { return items[i].CapturedAt.After(items[j].CapturedAt) })
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}
func (r *ReadingRepository) Stats(ctx context.Context, equipmentID string, limit int) (domain.ReadingStats, error) {
	items, err := r.List(ctx, equipmentID, limit)
	if err != nil {
		return domain.ReadingStats{}, err
	}
	return domain.CalculateReadingStats(items), nil
}
func (r *ReadingRepository) Clear(ctx context.Context, equipmentID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byEquipment, equipmentID)
	return nil
}
