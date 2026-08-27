package domain

import (
	"testing"
	"time"
)

func TestCalibrationDetectsOutOfToleranceReading(t *testing.T) {
	calibration := NewCalibration("CAL-1", "EQ-1", "operator", 11, 10, 0.5, time.Now())
	if !calibration.IsOutOfTolerance() {
		t.Fatal("expected tolerance breach")
	}
}

func TestEquipmentTransitions(t *testing.T) {
	equipment := NewEquipment("EQ-1", "scope", "lab")
	equipment.MarkPending(time.Now())
	if equipment.CanAcceptCalibration() {
		t.Fatal("pending equipment must reject another calibration")
	}
}
