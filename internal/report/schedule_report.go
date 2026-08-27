package report

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

type ScheduleReport struct {
	Total     int `json:"total"`
	Draft     int `json:"draft"`
	Published int `json:"published"`
	Cancelled int `json:"cancelled"`
}

func BuildScheduleReport(items []domain.CalibrationSchedule) ScheduleReport {
	result := ScheduleReport{Total: len(items)}
	for _, item := range items {
		if item.State == domain.ScheduleDraft {
			result.Draft++
		}
		if item.State == domain.SchedulePublished {
			result.Published++
		}
		if item.State == domain.ScheduleCancelled {
			result.Cancelled++
		}
	}
	return result
}
func LoadScheduleReport(ctx context.Context, repo *store.ScheduleRepository, equipmentID string) (ScheduleReport, error) {
	items, err := repo.List(ctx, equipmentID)
	if err != nil {
		return ScheduleReport{}, err
	}
	return BuildScheduleReport(items), nil
}
