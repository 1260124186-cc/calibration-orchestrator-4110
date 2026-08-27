package workflow

import "calibration-orchestrator/internal/domain"

type DispatchSummary struct {
	Total      int `json:"total"`
	Ready      int `json:"ready"`
	Dispatched int `json:"dispatched"`
	Completed  int `json:"completed"`
}

func SummarizePlans(plans []domain.MaintenancePlan) DispatchSummary {
	s := DispatchSummary{Total: len(plans)}
	for _, plan := range plans {
		switch plan.State {
		case domain.PlanReady:
			s.Ready += 1
		case domain.PlanDispatched:
			s.Dispatched += 1
		default:
			if plan.State == domain.PlanCompleted {
				s.Completed += 1
			}
		}
	}
	return s
}
