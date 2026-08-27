package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sort"
	"sync"
)

type ScheduleRepository struct {
	mu        sync.RWMutex
	schedules map[string]domain.CalibrationSchedule
}

func NewScheduleRepository() *ScheduleRepository {
	return &ScheduleRepository{schedules: map[string]domain.CalibrationSchedule{}}
}
func (r *ScheduleRepository) Get(ctx context.Context, id string) (domain.CalibrationSchedule, error) {
	if err := ctx.Err(); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if id == "" {
		return domain.CalibrationSchedule{}, domain.ErrInvalidInput
	}
	item, ok := r.schedules[id]
	if !ok {
		return domain.CalibrationSchedule{}, domain.ErrScheduleNotFound
	}
	return item, nil
}
func (r *ScheduleRepository) Save(ctx context.Context, item domain.CalibrationSchedule) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == "" {
		return domain.ErrInvalidInput
	}
	if !item.Window.Valid() {
		return domain.ErrInvalidInput
	}
	if _, exists := r.schedules[item.ID]; exists {
		return domain.ErrDuplicateActivity
	}
	r.schedules[item.ID] = item
	return nil
}
func (r *ScheduleRepository) Update(ctx context.Context, item domain.CalibrationSchedule) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == "" {
		return domain.ErrInvalidInput
	}
	if _, exists := r.schedules[item.ID]; !exists {
		return domain.ErrScheduleNotFound
	}
	r.schedules[item.ID] = item
	return nil
}
func (r *ScheduleRepository) List(ctx context.Context, equipmentID string) ([]domain.CalibrationSchedule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.CalibrationSchedule{}
	for _, item := range r.schedules {
		if equipmentID == "" || item.EquipmentID == equipmentID {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Window.Start.Before(result[j].Window.Start) })
	return result, nil
}
func (r *ScheduleRepository) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == "" {
		return domain.ErrInvalidInput
	}
	if _, ok := r.schedules[id]; !ok {
		return domain.ErrScheduleNotFound
	}
	delete(r.schedules, id)
	return nil
}
func (r *ScheduleRepository) Count(ctx context.Context, equipmentID string) (int, error) {
	items, err := r.List(ctx, equipmentID)
	return len(items), err
}
