package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
	"strings"
	"time"
)

type ScheduleInput struct {
	EquipmentID string    `json:"equipment_id"`
	Creator     string    `json:"creator"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	Notes       string    `json:"notes"`
}
type ScheduleService struct {
	equipment store.Repository
	schedules *store.ScheduleRepository
	ids       *IDGenerator
	clock     Clock
}

func NewScheduleService(equipment store.Repository, schedules *store.ScheduleRepository, ids *IDGenerator, clock Clock) *ScheduleService {
	return &ScheduleService{equipment: equipment, schedules: schedules, ids: ids, clock: clock}
}
func (s *ScheduleService) Create(ctx context.Context, input ScheduleInput) (domain.CalibrationSchedule, error) {
	if strings.TrimSpace(input.EquipmentID) == "" || strings.TrimSpace(input.Creator) == "" {
		return domain.CalibrationSchedule{}, domain.ErrInvalidInput
	}
	if _, err := s.equipment.GetEquipment(ctx, input.EquipmentID); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	schedule, err := domain.NewSchedule(s.ids.Next("SCH"), input.EquipmentID, strings.TrimSpace(input.Creator), domain.CalibrationWindow{Start: input.Start, End: input.End}, strings.TrimSpace(input.Notes), s.clock.Now())
	if err != nil {
		return domain.CalibrationSchedule{}, err
	}
	existing, err := s.schedules.List(ctx, input.EquipmentID)
	if err != nil {
		return domain.CalibrationSchedule{}, err
	}
	if !domain.ScheduleConflicts(schedule, existing) {
		return domain.CalibrationSchedule{}, domain.ErrInvalidTransition
	}
	if err := s.schedules.Save(ctx, schedule); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	return schedule, nil
}
func (s *ScheduleService) Publish(ctx context.Context, id string) (domain.CalibrationSchedule, error) {
	schedule, err := s.schedules.Get(ctx, id)
	if err != nil {
		return domain.CalibrationSchedule{}, err
	}
	if err := schedule.Publish(s.clock.Now()); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	if err := s.schedules.Save(ctx, schedule); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	return schedule, nil
}
func (s *ScheduleService) Cancel(ctx context.Context, id string) (domain.CalibrationSchedule, error) {
	schedule, err := s.schedules.Get(ctx, id)
	if err != nil {
		return domain.CalibrationSchedule{}, err
	}
	if err := schedule.Cancel(); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	if err := s.schedules.Save(ctx, schedule); err != nil {
		return domain.CalibrationSchedule{}, err
	}
	return schedule, nil
}
