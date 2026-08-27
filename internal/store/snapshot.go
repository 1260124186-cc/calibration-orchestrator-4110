package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sort"
)

type Snapshot struct {
	Equipment  []domain.Equipment       `json:"equipment"`
	Plans      []domain.MaintenancePlan `json:"plans"`
	Activities []domain.Activity        `json:"activities"`
}

func Capture(ctx context.Context, repo Repository) (Snapshot, error) {
	equipment, err := repo.ListEquipment(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	plans, err := repo.ListPlans(ctx, "")
	if err != nil {
		return Snapshot{}, err
	}
	activities, err := repo.ListActivities(ctx, "")
	if err != nil {
		return Snapshot{}, err
	}
	sort.Slice(equipment, func(i, j int) bool { return equipment[i].ID < equipment[j].ID })
	sort.Slice(plans, func(i, j int) bool { return plans[i].ID < plans[j].ID })
	sort.Slice(activities, func(i, j int) bool { return activities[i].ID < activities[j].ID })
	return Snapshot{Equipment: equipment, Plans: plans, Activities: activities}, nil
}
