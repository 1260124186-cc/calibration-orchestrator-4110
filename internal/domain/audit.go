package domain

import "time"

type AuditOutcome string

const (
	AuditPass AuditOutcome = "pass"
	AuditWarn AuditOutcome = "warn"
	AuditFail AuditOutcome = "fail"
)

type AuditEntry struct {
	ID          string       `json:"id"`
	EquipmentID string       `json:"equipment_id"`
	Rule        string       `json:"rule"`
	Outcome     AuditOutcome `json:"outcome"`
	Evidence    string       `json:"evidence"`
	At          time.Time    `json:"at"`
}

func NewAuditEntry(id, equipmentID, rule string, outcome AuditOutcome, evidence string, at time.Time) (AuditEntry, error) {
	if id == "" || equipmentID == "" || rule == "" || evidence == "" || at.IsZero() {
		return AuditEntry{}, ErrInvalidInput
	}
	if outcome != AuditPass && outcome != AuditWarn && outcome != AuditFail {
		return AuditEntry{}, ErrInvalidInput
	}
	return AuditEntry{ID: id, EquipmentID: equipmentID, Rule: rule, Outcome: outcome, Evidence: evidence, At: at.UTC()}, nil
}
func (e AuditEntry) RequiresEscalation() bool { return e.Outcome == AuditFail }

type AuditSummary struct {
	Passed   int `json:"passed"`
	Warnings int `json:"warnings"`
	Failed   int `json:"failed"`
}

func SummarizeAudits(entries []AuditEntry) AuditSummary {
	summary := AuditSummary{}
	for _, entry := range entries {
		if entry.Outcome == AuditPass {
			summary.Passed++
			continue
		}
		if entry.Outcome == AuditWarn {
			summary.Warnings++
			continue
		}
		if entry.Outcome == AuditFail {
			summary.Failed++
		}
	}
	return summary
}
func (s AuditSummary) Compliant() bool { return s.Failed == 0 }
