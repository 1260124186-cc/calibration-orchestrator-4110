package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sort"
	"sync"
)

type AuditRepository struct {
	mu      sync.RWMutex
	entries []domain.AuditEntry
}

func NewAuditRepository() *AuditRepository { return &AuditRepository{entries: []domain.AuditEntry{}} }
func (r *AuditRepository) Append(ctx context.Context, entry domain.AuditEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.entries {
		if existing.ID == entry.ID {
			return domain.ErrDuplicateActivity
		}
	}
	r.entries = append(r.entries, entry)
	return nil
}
func (r *AuditRepository) List(ctx context.Context, equipmentID string) ([]domain.AuditEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.AuditEntry{}
	for _, entry := range r.entries {
		if equipmentID == "" || entry.EquipmentID == equipmentID {
			result = append(result, entry)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].At.Before(result[j].At) })
	return result, nil
}
func (r *AuditRepository) Summary(ctx context.Context, equipmentID string) (domain.AuditSummary, error) {
	entries, err := r.List(ctx, equipmentID)
	if err != nil {
		return domain.AuditSummary{}, err
	}
	return domain.SummarizeAudits(entries), nil
}
