package workflow

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/service"
	"calibration-orchestrator/internal/store"
	"context"
	"strings"
)

type DispatchInput struct {
	Engineer string `json:"engineer"`
}
type Dispatcher struct {
	repo  store.Repository
	ids   *service.IDGenerator
	clock service.Clock
}

func NewDispatcher(repo store.Repository, ids *service.IDGenerator, clock service.Clock) *Dispatcher {
	return &Dispatcher{repo: repo, ids: ids, clock: clock}
}

func (d *Dispatcher) Dispatch(ctx context.Context, planID string, input DispatchInput) (domain.MaintenancePlan, error) {
	if strings.TrimSpace(planID) == "" || strings.TrimSpace(input.Engineer) == "" {
		return domain.MaintenancePlan{}, domain.ErrInvalidInput
	}
	plan, err := d.repo.GetPlan(ctx, planID)
	if err != nil {
		return domain.MaintenancePlan{}, err
	}
	if !plan.CanDispatch() {
		return domain.MaintenancePlan{}, domain.ErrInvalidTransition
	}
	equipment, err := d.repo.GetEquipment(ctx, plan.EquipmentID)
	if err != nil {
		return domain.MaintenancePlan{}, err
	}
	now := d.clock.Now()
	plan.Dispatch(strings.TrimSpace(input.Engineer), now)
	equipment.MarkRepairing(now)
	if err := d.repo.SavePlan(ctx, plan); err != nil {
		return domain.MaintenancePlan{}, err
	}
	if err := d.repo.SaveEquipment(ctx, equipment); err != nil {
		return domain.MaintenancePlan{}, err
	}
	if err := d.repo.AppendActivity(ctx, domain.NewActivity(d.ids.Next("ACT"), equipment.ID, domain.ActivityDispatched, plan.Engineer, plan.ID, now)); err != nil {
		return domain.MaintenancePlan{}, err
	}
	return plan, nil
}
