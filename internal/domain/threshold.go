package domain

import "sort"

type ThresholdBand struct {
	Name     string  `json:"name"`
	Minimum  float64 `json:"minimum"`
	Maximum  float64 `json:"maximum"`
	Severity int     `json:"severity"`
}
type ThresholdProfile struct {
	EquipmentClass string          `json:"equipment_class"`
	Bands          []ThresholdBand `json:"bands"`
}

func DefaultThresholdProfile() ThresholdProfile {
	return ThresholdProfile{EquipmentClass: "general", Bands: []ThresholdBand{{Name: "normal", Minimum: 9.5, Maximum: 10.5, Severity: 0}, {Name: "warning-low", Minimum: 8, Maximum: 9.499, Severity: 2}, {Name: "warning-high", Minimum: 10.501, Maximum: 12, Severity: 2}, {Name: "critical-low", Minimum: -100, Maximum: 7.999, Severity: 1}, {Name: "critical-high", Minimum: 12.001, Maximum: 500, Severity: 1}}}
}

func (p ThresholdProfile) Validate() error {
	if p.EquipmentClass == "" || len(p.Bands) == 0 {
		return ErrInvalidInput
	}
	for _, band := range p.Bands {
		if band.Name == "" || band.Minimum > band.Maximum || band.Severity < 0 {
			return ErrInvalidInput
		}
	}
	return nil
}

func (p ThresholdProfile) Classify(value float64) (ThresholdBand, bool) {
	for _, band := range p.Bands {
		if value >= band.Minimum && value <= band.Maximum {
			return band, true
		}
	}
	return ThresholdBand{}, false
}

func (p ThresholdProfile) HighestSeverity() int {
	highest := 0
	for _, band := range p.Bands {
		if band.Severity > highest {
			highest = band.Severity
		}
	}
	return highest
}
func (p ThresholdProfile) OrderedBands() []ThresholdBand {
	copied := append([]ThresholdBand(nil), p.Bands...)
	sort.Slice(copied, func(i, j int) bool { return copied[i].Minimum < copied[j].Minimum })
	return copied
}
func (p ThresholdProfile) RequiresImmediateAttention(value float64) bool {
	band, ok := p.Classify(value)
	return ok && band.Severity == 1
}
