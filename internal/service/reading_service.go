package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
	"time"
)

type ReadingService struct {
	equipment store.Repository
	readings  *store.ReadingRepository
	clock     Clock
}

func NewReadingService(equipment store.Repository, readings *store.ReadingRepository, clock Clock) *ReadingService {
	return &ReadingService{equipment: equipment, readings: readings, clock: clock}
}
func (s *ReadingService) Record(ctx context.Context, equipmentID string, value float64, source string, at time.Time) (domain.Reading, error) {
	if _, err := s.equipment.GetEquipment(ctx, equipmentID); err != nil {
		return domain.Reading{}, err
	}
	if at.IsZero() {
		at = s.clock.Now()
	}
	reading, err := domain.NewReading(equipmentID, value, source, at)
	if err != nil {
		return domain.Reading{}, err
	}
	if err := s.readings.Append(ctx, reading); err != nil {
		return domain.Reading{}, err
	}
	return reading, nil
}
func (s *ReadingService) Stats(ctx context.Context, equipmentID string, limit int) (domain.ReadingStats, error) {
	if _, err := s.equipment.GetEquipment(ctx, equipmentID); err != nil {
		return domain.ReadingStats{}, err
	}
	return s.readings.Stats(ctx, equipmentID, limit)
}
func (s *ReadingService) Assess(ctx context.Context, equipmentID string, limit int, baseline, maxDrift float64) (domain.DriftAssessment, error) {
	stats, err := s.Stats(ctx, equipmentID, limit)
	if err != nil {
		return domain.DriftAssessment{}, err
	}
	return domain.AssessDrift(stats, baseline, maxDrift), nil
}
