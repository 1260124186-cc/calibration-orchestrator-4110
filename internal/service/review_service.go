package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

type ReviewInput struct {
	Reviewer string `json:"reviewer"`
	Approved bool   `json:"approved"`
}

type ReviewResult struct {
	Calibration domain.Calibration      `json:"calibration"`
	Plan        *domain.MaintenancePlan `json:"maintenance_plan,omitempty"`
}

type ReviewService struct {
	repo   store.Repository
	policy domain.CalibrationPolicy
	ids    *IDGenerator
	clock  Clock
}

func NewReviewService(repo store.Repository, policy domain.CalibrationPolicy, ids *IDGenerator, clock Clock) *ReviewService {
	return &ReviewService{repo: repo, policy: policy, ids: ids, clock: clock}
}

func (s *ReviewService) Review(ctx context.Context, calibrationID string, input ReviewInput) (ReviewResult, error) {
	if !required(calibrationID) || !required(input.Reviewer) {
		return ReviewResult{}, domain.ErrInvalidInput
	}
	calibration, err := s.repo.GetCalibration(ctx, calibrationID)
	if err != nil {
		return ReviewResult{}, err
	}
	if !calibration.CanReview() {
		return ReviewResult{}, domain.ErrInvalidTransition
	}
	equipment, err := s.repo.GetEquipment(ctx, calibration.EquipmentID)
	if err != nil {
		return ReviewResult{}, err
	}
	now := s.clock.Now()
	var plan *domain.MaintenancePlan
	if input.Approved && !calibration.IsOutOfTolerance() {
		calibration.Approve(normalized(input.Reviewer), now)
		equipment.MarkAvailable(calibration.MeasuredValue, now)
	} else {
		calibration.Approve(normalized(input.Reviewer), now)
		equipment.MarkAttention(now)
		created := domain.NewMaintenancePlan(s.ids.Next("PLAN"), equipment.ID, calibration.ID, s.policy.ReasonFor(calibration), s.policy.PriorityFor(calibration), now)
		if err := s.repo.SavePlan(ctx, created); err != nil {
			return ReviewResult{}, err
		}
		plan = &created
		if err := s.repo.AppendActivity(ctx, domain.NewActivity(s.ids.Next("ACT"), equipment.ID, domain.ActivityPlanned, input.Reviewer, created.ID, now)); err != nil {
			return ReviewResult{}, err
		}
	}
	if err := s.repo.SaveCalibration(ctx, calibration); err != nil {
		return ReviewResult{}, err
	}
	if err := s.repo.SaveEquipment(ctx, equipment); err != nil {
		return ReviewResult{}, err
	}
	if err := s.repo.AppendActivity(ctx, domain.NewActivity(s.ids.Next("ACT"), equipment.ID, domain.ActivityReviewed, input.Reviewer, calibration.ID, now)); err != nil {
		return ReviewResult{}, err
	}
	return ReviewResult{Calibration: calibration, Plan: plan}, nil
}
