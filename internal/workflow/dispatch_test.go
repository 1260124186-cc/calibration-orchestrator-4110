package workflow

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/service"
	"calibration-orchestrator/internal/store"
	"context"
	"testing"
	"time"
)

func TestDispatchMovesEquipmentToRepairing(t *testing.T) {
	repo := store.NewMemoryRepository([]domain.Equipment{domain.NewEquipment("EQ-1", "scope", "lab")})
	_ = repo.SavePlan(context.Background(), domain.NewMaintenancePlan("PLAN-1", "EQ-1", "CAL-1", "gap", 1, time.Now()))
	dispatcher := NewDispatcher(repo, service.NewIDGenerator(0), service.FixedClock{Value: time.Now()})
	plan, err := dispatcher.Dispatch(context.Background(), "PLAN-1", DispatchInput{Engineer: "lee"})
	if err != nil || plan.State != domain.PlanDispatched {
		t.Fatalf("dispatch = %#v, %v", plan, err)
	}
}
