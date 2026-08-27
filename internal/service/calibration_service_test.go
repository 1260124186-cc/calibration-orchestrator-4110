package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
	"testing"
	"time"
)

func TestSubmitMarksEquipmentPending(t *testing.T) {
	repo := store.NewMemoryRepository([]domain.Equipment{domain.NewEquipment("EQ-1", "scope", "lab")})
	clock := FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	service := NewCalibrationService(repo, domain.DefaultCalibrationPolicy(), NewIDGenerator(0), clock)
	result, err := service.Submit(context.Background(), SubmitCalibrationInput{EquipmentID: "EQ-1", Operator: "mira", MeasuredValue: 10.1})
	if err != nil || result.Status != domain.CalibrationPending {
		t.Fatalf("unexpected result: %#v, %v", result, err)
	}
	equipment, _ := repo.GetEquipment(context.Background(), "EQ-1")
	if equipment.State != domain.EquipmentPending {
		t.Fatalf("state = %s", equipment.State)
	}
}
