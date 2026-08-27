package report

import (
	"calibration-orchestrator/internal/domain"
	"context"
)

type ActivityReport struct {
	Events     []domain.Activity `json:"events"`
	Submitted  int               `json:"submitted"`
	Reviewed   int               `json:"reviewed"`
	Dispatched int               `json:"dispatched"`
}

func (r *Reporter) Activity(ctx context.Context) (ActivityReport, error) {
	events, err := r.repo.ListActivities(ctx, "")
	if err != nil {
		return ActivityReport{}, err
	}
	result := ActivityReport{Events: events}
	for _, event := range events {
		switch event.Type {
		case domain.ActivitySubmitted:
			result.Submitted++
		case domain.ActivityReviewed:
			result.Reviewed++
		case domain.ActivityDispatched:
			result.Dispatched++
		}
	}
	return result, nil
}
