package service

import (
	"calibration-orchestrator/internal/domain"
	"context"
)

type BulkResult struct {
	Accepted int      `json:"accepted"`
	Rejected int      `json:"rejected"`
	Errors   []string `json:"errors"`
}

func (s *CalibrationService) SubmitBatch(ctx context.Context, inputs []SubmitCalibrationInput) BulkResult {
	result := BulkResult{Errors: []string{}}
	for _, input := range inputs {
		if _, err := s.Submit(ctx, input); err != nil {
			result.Rejected++
			result.Errors = append(result.Errors, err.Error())
		} else {
			result.Accepted++
		}
	}
	return result
}
func (s *CalibrationService) ValidateBatch(ctx context.Context, inputs []SubmitCalibrationInput) error {
	if len(inputs) == 0 {
		return domain.ErrInvalidInput
	}
	for _, input := range inputs {
		if _, err := s.repo.GetEquipment(ctx, input.EquipmentID); err != nil {
			return err
		}
		if err := s.policy.ValidateReading(input.MeasuredValue); err != nil {
			return err
		}
	}
	return nil
}
