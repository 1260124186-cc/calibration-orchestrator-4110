package domain

import "time"

type CalibrationStatus string

const (
	CalibrationPending  CalibrationStatus = "pending_review"
	CalibrationApproved CalibrationStatus = "approved"
	CalibrationRejected CalibrationStatus = "rejected"
)

type Calibration struct {
	ID            string            `json:"id"`
	EquipmentID   string            `json:"equipment_id"`
	Operator      string            `json:"operator"`
	MeasuredValue float64           `json:"measured_value"`
	Baseline      float64           `json:"baseline"`
	Tolerance     float64           `json:"tolerance"`
	Status        CalibrationStatus `json:"status"`
	SubmittedAt   time.Time         `json:"submitted_at"`
	ReviewedAt    *time.Time        `json:"reviewed_at,omitempty"`
	Reviewer      string            `json:"reviewer,omitempty"`
}

func NewCalibration(id, equipmentID, operator string, measured, baseline, tolerance float64, now time.Time) Calibration {
	return Calibration{ID: id, EquipmentID: equipmentID, Operator: operator, MeasuredValue: measured, Baseline: baseline, Tolerance: tolerance, Status: CalibrationPending, SubmittedAt: now.UTC()}
}

func (c Calibration) IsOutOfTolerance() bool {
	delta := c.MeasuredValue - c.Baseline
	if delta < 0 {
		delta = -delta
	}
	return delta > c.Tolerance
}

func (c Calibration) CanReview() bool { return c.Status == CalibrationPending }

func (c *Calibration) Approve(reviewer string, now time.Time) {
	c.Status, c.Reviewer = CalibrationApproved, reviewer
	t := now.UTC()
	c.ReviewedAt = &t
}

func (c *Calibration) Reject(reviewer string, now time.Time) {
	c.Status, c.Reviewer = CalibrationRejected, reviewer
	t := now.UTC()
	c.ReviewedAt = &t
}
