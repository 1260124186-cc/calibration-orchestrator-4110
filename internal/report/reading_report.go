package report

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

type ReadingReport struct {
	EquipmentID string                 `json:"equipment_id"`
	Stats       domain.ReadingStats    `json:"stats"`
	Assessment  domain.DriftAssessment `json:"assessment"`
}

func BuildReadingReport(id string, stats domain.ReadingStats, assessment domain.DriftAssessment) ReadingReport {
	return ReadingReport{EquipmentID: id, Stats: stats, Assessment: assessment}
}
func LoadReadingReport(ctx context.Context, repo *store.ReadingRepository, id string, limit int, baseline, maxDrift float64) (ReadingReport, error) {
	stats, err := repo.Stats(ctx, id, limit)
	if err != nil {
		return ReadingReport{}, err
	}
	return BuildReadingReport(id, stats, domain.AssessDrift(stats, baseline, maxDrift)), nil
}
