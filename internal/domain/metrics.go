package domain

import "time"

type Reading struct {
	EquipmentID string    `json:"equipment_id"`
	Value       float64   `json:"value"`
	CapturedAt  time.Time `json:"captured_at"`
	Source      string    `json:"source"`
}

func NewReading(equipmentID string, value float64, source string, at time.Time) (Reading, error) {
	if equipmentID == "" || source == "" || at.IsZero() {
		return Reading{}, ErrInvalidInput
	}
	return Reading{EquipmentID: equipmentID, Value: value, Source: source, CapturedAt: at.UTC()}, nil
}

type ReadingStats struct {
	Count   int      `json:"count"`
	Minimum float64  `json:"minimum"`
	Maximum float64  `json:"maximum"`
	Average float64  `json:"average"`
	Latest  *Reading `json:"latest,omitempty"`
}

func CalculateReadingStats(readings []Reading) ReadingStats {
	if len(readings) == 0 {
		return ReadingStats{}
	}
	stats := ReadingStats{Count: len(readings), Minimum: readings[0].Value, Maximum: readings[0].Value}
	var sum float64
	for i := range readings {
		item := readings[i]
		sum += item.Value
		if item.Value < stats.Minimum {
			stats.Minimum = item.Value
		}
		if item.Value > stats.Maximum {
			stats.Maximum = item.Value
		}
		if stats.Latest == nil || item.CapturedAt.After(stats.Latest.CapturedAt) {
			copy := item
			stats.Latest = &copy
		}
	}
	stats.Average = sum / float64(stats.Count)
	return stats
}
func (s ReadingStats) Spread() float64             { return s.Maximum - s.Minimum }
func (s ReadingStats) HasSamples() bool            { return s.Count > 0 }
func (s ReadingStats) IsStable(limit float64) bool { return s.HasSamples() && s.Spread() <= limit }

type DriftAssessment struct {
	Drift  float64 `json:"drift"`
	Stable bool    `json:"stable"`
	Action string  `json:"action"`
}

func AssessDrift(stats ReadingStats, baseline, maximumDrift float64) DriftAssessment {
	if !stats.HasSamples() {
		return DriftAssessment{Action: "collect readings"}
	}
	drift := stats.Average - baseline
	if drift < 0 {
		drift = -drift
	}
	stable := stats.IsStable(maximumDrift)
	action := "accept"
	if drift > maximumDrift {
		action = "review calibration"
	}
	if !stable {
		action = "collect more readings"
	}
	return DriftAssessment{Drift: drift, Stable: stable, Action: action}
}
