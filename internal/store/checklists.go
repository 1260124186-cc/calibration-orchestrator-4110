package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sync"
)

type ChecklistRepository struct {
	mu    sync.RWMutex
	items map[string]domain.MaintenanceChecklist
}

func NewChecklistRepository() *ChecklistRepository {
	return &ChecklistRepository{items: map[string]domain.MaintenanceChecklist{}}
}
func (r *ChecklistRepository) Get(ctx context.Context, id string) (domain.MaintenanceChecklist, error) {
	if err := ctx.Err(); err != nil {
		return domain.MaintenanceChecklist{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if id == "" {
		return domain.MaintenanceChecklist{}, domain.ErrInvalidInput
	}
	item, ok := r.items[id]
	if !ok {
		return domain.MaintenanceChecklist{}, domain.ErrPlanNotFound
	}
	return item, nil
}
func (r *ChecklistRepository) Save(ctx context.Context, item domain.MaintenanceChecklist) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == "" {
		return domain.ErrInvalidInput
	}
	r.items[item.ID] = item
	return nil
}
func (r *ChecklistRepository) ForPlan(ctx context.Context, planID string) ([]domain.MaintenanceChecklist, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.MaintenanceChecklist{}
	for _, item := range r.items {
		if item.PlanID == planID {
			result = append(result, item)
		}
	}
	return result, nil
}
func (r *ChecklistRepository) ForEquipment(ctx context.Context, equipmentID string) ([]domain.MaintenanceChecklist, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.MaintenanceChecklist{}
	for _, item := range r.items {
		if item.EquipmentID == equipmentID {
			result = append(result, item)
		}
	}
	return result, nil
}
func (r *ChecklistRepository) CountOpen(ctx context.Context, equipmentID string) (int, error) {
	items, err := r.ForEquipment(ctx, equipmentID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, item := range items {
		if item.State == domain.ChecklistOpen {
			count++
		}
	}
	return count, nil
}
