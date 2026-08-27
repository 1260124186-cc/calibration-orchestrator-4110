package report

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
	"sort"
)

type EquipmentReport struct {
	Equipment    domain.Equipment         `json:"equipment"`
	Calibrations []domain.Calibration     `json:"calibrations"`
	Plans        []domain.MaintenancePlan `json:"plans"`
	Activities   []domain.Activity        `json:"activities"`
}
type Reporter struct{ repo store.Repository }

func NewReporter(repo store.Repository) *Reporter { return &Reporter{repo: repo} }

func (r *Reporter) ForEquipment(ctx context.Context, id string) (EquipmentReport, error) {
	equipment, err := r.repo.GetEquipment(ctx, id)
	if err != nil {
		return EquipmentReport{}, err
	}
	calibrations, err := r.repo.ListCalibrations(ctx, id)
	if err != nil {
		return EquipmentReport{}, err
	}
	plans, err := r.repo.ListPlans(ctx, id)
	if err != nil {
		return EquipmentReport{}, err
	}
	activities, err := r.repo.ListActivities(ctx, id)
	if err != nil {
		return EquipmentReport{}, err
	}
	sort.Slice(activities, func(i, j int) bool { return activities[i].At.Before(activities[j].At) })
	return EquipmentReport{Equipment: equipment, Calibrations: calibrations, Plans: plans, Activities: activities}, nil
}
