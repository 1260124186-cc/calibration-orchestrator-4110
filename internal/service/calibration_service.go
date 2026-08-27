package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

type SubmitCalibrationInput struct {
	EquipmentID   string  `json:"equipment_id"`
	Operator      string  `json:"operator"`
	MeasuredValue float64 `json:"measured_value"`
}

type CalibrationService struct {
	repo   store.Repository
	policy domain.CalibrationPolicy
	ids    *IDGenerator
	clock  Clock
}

func NewCalibrationService(repo store.Repository, policy domain.CalibrationPolicy, ids *IDGenerator, clock Clock) *CalibrationService {
	return &CalibrationService{repo: repo, policy: policy, ids: ids, clock: clock}
}

func (s *CalibrationService) Submit(ctx context.Context, input SubmitCalibrationInput) (domain.Calibration, error) {
	if !required(input.EquipmentID) || !required(input.Operator) {
		return domain.Calibration{}, domain.ErrInvalidInput
	}
	if err := s.policy.ValidateReading(input.MeasuredValue); err != nil {
		return domain.Calibration{}, err
	}
	equipment, err := s.repo.GetEquipment(ctx, normalized(input.EquipmentID))
	if err != nil {
		return domain.Calibration{}, err
	}
	if !equipment.CanAcceptCalibration() {
		return domain.Calibration{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	calibration := domain.NewCalibration(s.ids.Next("CAL"), equipment.ID, normalized(input.Operator), input.MeasuredValue, s.policy.DefaultBaseline, s.policy.DefaultTolerance, now)
	equipment.MarkPending(now)
	if err := s.repo.SaveCalibration(ctx, calibration); err != nil {
		return domain.Calibration{}, err
	}
	if err := s.repo.SaveEquipment(ctx, equipment); err != nil {
		return domain.Calibration{}, err
	}
	activity := domain.NewActivity(s.ids.Next("ACT"), equipment.ID, domain.ActivitySubmitted, calibration.Operator, calibration.ID, now)
	if err := s.repo.AppendActivity(ctx, activity); err != nil {
		return domain.Calibration{}, err
	}
	return calibration, nil
}
