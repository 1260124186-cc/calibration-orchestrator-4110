package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
)

type Repository interface {
	GetEquipment(context.Context, string) (domain.Equipment, error)
	SaveEquipment(context.Context, domain.Equipment) error
	ListEquipment(context.Context) ([]domain.Equipment, error)
	GetCalibration(context.Context, string) (domain.Calibration, error)
	SaveCalibration(context.Context, domain.Calibration) error
	ListCalibrations(context.Context, string) ([]domain.Calibration, error)
	GetPlan(context.Context, string) (domain.MaintenancePlan, error)
	SavePlan(context.Context, domain.MaintenancePlan) error
	ListPlans(context.Context, string) ([]domain.MaintenancePlan, error)
	AppendActivity(context.Context, domain.Activity) error
	ListActivities(context.Context, string) ([]domain.Activity, error)
}
