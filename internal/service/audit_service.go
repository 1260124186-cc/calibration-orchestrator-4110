package service

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

type AuditService struct {
	equipment store.Repository
	audits    *store.AuditRepository
	ids       *IDGenerator
	clock     Clock
}

func NewAuditService(equipment store.Repository, audits *store.AuditRepository, ids *IDGenerator, clock Clock) *AuditService {
	return &AuditService{equipment: equipment, audits: audits, ids: ids, clock: clock}
}
func (s *AuditService) Record(ctx context.Context, equipmentID, rule string, outcome domain.AuditOutcome, evidence string) (domain.AuditEntry, error) {
	if _, err := s.equipment.GetEquipment(ctx, equipmentID); err != nil {
		return domain.AuditEntry{}, err
	}
	entry, err := domain.NewAuditEntry(s.ids.Next("AUD"), equipmentID, rule, outcome, evidence, s.clock.Now())
	if err != nil {
		return domain.AuditEntry{}, err
	}
	if err := s.audits.Append(ctx, entry); err != nil {
		return domain.AuditEntry{}, err
	}
	return entry, nil
}
func (s *AuditService) Summary(ctx context.Context, equipmentID string) (domain.AuditSummary, error) {
	return s.audits.Summary(ctx, equipmentID)
}
