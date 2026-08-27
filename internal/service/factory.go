package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
)

type Services struct {
	Calibration *CalibrationService
	Review      *ReviewService
}

func NewServices(repo store.Repository) Services {
	ids := NewIDGenerator(100)
	clock := SystemClock{}
	policy := domain.DefaultCalibrationPolicy()
	return Services{Calibration: NewCalibrationService(repo, policy, ids, clock), Review: NewReviewService(repo, policy, ids, clock)}
}
