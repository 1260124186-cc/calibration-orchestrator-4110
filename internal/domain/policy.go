package domain

type CalibrationPolicy struct {
	DefaultBaseline  float64
	DefaultTolerance float64
	HighPriorityGap  float64
}

func DefaultCalibrationPolicy() CalibrationPolicy {
	return CalibrationPolicy{DefaultBaseline: 10, DefaultTolerance: 0.5, HighPriorityGap: 2}
}

func (p CalibrationPolicy) ValidateReading(value float64) error {
	if value < -100 || value > 500 {
		return ErrInvalidInput
	}
	return nil
}

func (p CalibrationPolicy) PriorityFor(c Calibration) int {
	delta := c.MeasuredValue - c.Baseline
	if delta < 0 {
		delta = -delta
	}
	if delta <= p.HighPriorityGap {
		return 1
	}
	return 2
}

func (p CalibrationPolicy) ReasonFor(c Calibration) string {
	if c.IsOutOfTolerance() {
		return "reading exceeds allowed calibration tolerance"
	}
	return "scheduled preventive maintenance"
}
