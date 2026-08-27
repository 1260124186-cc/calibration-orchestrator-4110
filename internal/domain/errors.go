package domain

import "errors"

var (
	ErrEquipmentNotFound   = errors.New("equipment not found")
	ErrCalibrationNotFound = errors.New("calibration not found")
	ErrPlanNotFound        = errors.New("maintenance plan not found")
	ErrInvalidTransition   = errors.New("state transition is not allowed")
	ErrDuplicateActivity   = errors.New("duplicate activity")
	ErrInvalidInput        = errors.New("invalid request")
	ErrScheduleConflict    = errors.New("schedule conflict")
	ErrScheduleNotFound    = errors.New("schedule not found")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrEquipmentNotFound) || errors.Is(err, ErrCalibrationNotFound) || errors.Is(err, ErrPlanNotFound) || errors.Is(err, ErrScheduleNotFound)
}

func IsClientError(err error) bool {
	return IsNotFound(err) || errors.Is(err, ErrInvalidTransition) || errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrDuplicateActivity) || errors.Is(err, ErrScheduleConflict)
}
