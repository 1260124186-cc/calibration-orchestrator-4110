package report

import (
	"calibration-orchestrator/internal/domain"
	"context"
)

type FleetReport struct {
	Total            int `json:"total"`
	Available        int `json:"available"`
	Pending          int `json:"pending"`
	NeedsMaintenance int `json:"needs_maintenance"`
	Repairing        int `json:"repairing"`
}

func (r *Reporter) Fleet(ctx context.Context) (FleetReport, error) {
	items, err := r.repo.ListEquipment(ctx)
	if err != nil {
		return FleetReport{}, err
	}
	report := FleetReport{Total: len(items)}
	for _, item := range items {
		switch item.State {
		case domain.EquipmentAvailable:
			report.Available++
		case domain.EquipmentPending:
			report.Pending++
		case domain.EquipmentAttention:
			report.NeedsMaintenance++
		case domain.EquipmentRepairing:
			report.Repairing++
		}
	}
	return report, nil
}
