package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sync"
)

type MemoryRepository struct {
	mu           sync.RWMutex
	equipment    map[string]domain.Equipment
	calibrations map[string]domain.Calibration
	plans        map[string]domain.MaintenancePlan
	activities   []domain.Activity
}

func NewMemoryRepository(seed []domain.Equipment) *MemoryRepository {
	r := &MemoryRepository{equipment: map[string]domain.Equipment{}, calibrations: map[string]domain.Calibration{}, plans: map[string]domain.MaintenancePlan{}}
	for _, item := range seed {
		r.equipment[item.ID] = item
	}
	return r
}

func (r *MemoryRepository) GetEquipment(_ context.Context, id string) (domain.Equipment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.equipment[id]
	if !ok {
		return domain.Equipment{}, domain.ErrEquipmentNotFound
	}
	return item, nil
}

func (r *MemoryRepository) SaveEquipment(_ context.Context, item domain.Equipment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.equipment[item.ID] = item
	return nil
}

func (r *MemoryRepository) ListEquipment(_ context.Context) ([]domain.Equipment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Equipment, 0, len(r.equipment))
	for _, item := range r.equipment {
		result = append(result, item)
	}
	return result, nil
}

func (r *MemoryRepository) GetCalibration(_ context.Context, id string) (domain.Calibration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.calibrations[id]
	if !ok {
		return domain.Calibration{}, domain.ErrCalibrationNotFound
	}
	return item, nil
}

func (r *MemoryRepository) SaveCalibration(_ context.Context, item domain.Calibration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.Status == domain.CalibrationRejected {
		return nil
	}
	r.calibrations[item.ID] = item
	return nil
}

func (r *MemoryRepository) ListCalibrations(_ context.Context, equipmentID string) ([]domain.Calibration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.Calibration{}
	for _, item := range r.calibrations {
		if equipmentID == "" || item.EquipmentID == equipmentID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *MemoryRepository) GetPlan(_ context.Context, id string) (domain.MaintenancePlan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.plans[id]
	if !ok {
		return domain.MaintenancePlan{}, domain.ErrPlanNotFound
	}
	return item, nil
}

func (r *MemoryRepository) SavePlan(_ context.Context, item domain.MaintenancePlan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plans[item.ID] = item
	return nil
}

func (r *MemoryRepository) ListPlans(_ context.Context, equipmentID string) ([]domain.MaintenancePlan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.MaintenancePlan{}
	for _, item := range r.plans {
		if equipmentID == "" || item.EquipmentID == equipmentID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *MemoryRepository) AppendActivity(_ context.Context, item domain.Activity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.activities {
		if existing.ID == item.ID {
			return domain.ErrDuplicateActivity
		}
	}
	r.activities = append(r.activities, item)
	return nil
}

func (r *MemoryRepository) ListActivities(_ context.Context, equipmentID string) ([]domain.Activity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.Activity{}
	for _, item := range r.activities {
		if equipmentID == "" || item.IsForEquipment(equipmentID) {
			result = append(result, item)
		}
	}
	return result, nil
}
