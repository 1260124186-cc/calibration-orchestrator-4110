package service

import (
	"context"
	"testing"
	"time"

	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
)

func TestReviewApprovedReadingRestoresEquipment(t *testing.T) {
	repo := store.NewMemoryRepository([]domain.Equipment{domain.NewEquipment("EQ-71", "vacuum gauge", "lab")})
	clock := FixedClock{Value: time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)}
	ids := NewIDGenerator(70)
	submit := NewCalibrationService(repo, domain.DefaultCalibrationPolicy(), ids, clock)
	review := NewReviewService(repo, domain.DefaultCalibrationPolicy(), ids, clock)
	calibration, err := submit.Submit(context.Background(), SubmitCalibrationInput{EquipmentID: "EQ-71", Operator: "mira", MeasuredValue: 10.1})
	if err != nil { t.Fatalf("submit: %v", err) }
	result, err := review.Review(context.Background(), calibration.ID, ReviewInput{Reviewer: "qa", Approved: true})
	if err != nil { t.Fatalf("review: %v", err) }
	if result.Calibration.Status != domain.CalibrationApproved { t.Fatalf("status = %s", result.Calibration.Status) }
	if result.Plan != nil { t.Fatal("normal reading must not create maintenance plan") }
	equipment, err := repo.GetEquipment(context.Background(), "EQ-71")
	if err != nil { t.Fatalf("equipment: %v", err) }
	if equipment.State != domain.EquipmentAvailable || equipment.LastReading != 10.1 { t.Fatalf("equipment after review = %#v", equipment) }
}
