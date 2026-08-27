package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"time"
)

func SeedRepository(now time.Time) *MemoryRepository {
	repo := NewMemoryRepository([]domain.Equipment{
		domain.NewEquipment("EQ-100", "Optical Bench", "Lab A"),
		domain.NewEquipment("EQ-200", "Thermal Chamber", "Lab B"),
		domain.NewEquipment("EQ-300", "Signal Analyzer", "Lab C"),
	})
	plan := domain.NewMaintenancePlan("PLAN-001", "EQ-200", "CAL-SEED", "scheduled inspection", 2, now)
	_ = repo.SavePlan(context.Background(), plan)
	return repo
}

func SeedActivity(repo Repository, now time.Time) error {
	return repo.AppendActivity(context.Background(), domain.NewActivity("ACT-SEED", "EQ-200", domain.ActivityPlanned, "system", "seed maintenance plan", now))
}
