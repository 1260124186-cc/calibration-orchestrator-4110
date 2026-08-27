package report

import (
	"calibration-orchestrator/internal/domain"
	"calibration-orchestrator/internal/store"
	"context"
)

// OperationsReport aggregates separate operational views for one laboratory device.
type OperationsReport struct {
	EquipmentID       string                    `json:"equipment_id"`
	Activity          ActivityReport            `json:"activity"`
	Schedules         ScheduleReport            `json:"schedules"`
	Readings          ReadingReport             `json:"readings"`
	OpenChecklists    int                       `json:"open_checklists"`
	NotificationState domain.NotificationDigest `json:"notification_state"`
}

type OperationsSources struct {
	Schedules     *store.ScheduleRepository
	Readings      *store.ReadingRepository
	Checklists    *store.ChecklistRepository
	Notifications *store.NotificationRepository
}

func (r *Reporter) Operations(ctx context.Context, id string, sources OperationsSources) (OperationsReport, error) {
	if _, err := r.repo.GetEquipment(ctx, id); err != nil {
		return OperationsReport{}, err
	}
	events, err := r.Activity(ctx)
	if err != nil {
		return OperationsReport{}, err
	}
	schedules, err := LoadScheduleReport(ctx, sources.Schedules, id)
	if err != nil {
		return OperationsReport{}, err
	}
	readings, err := LoadReadingReport(ctx, sources.Readings, id, 20, 10, 0.5)
	if err != nil {
		return OperationsReport{}, err
	}
	open, err := sources.Checklists.CountOpen(ctx, id)
	if err != nil {
		return OperationsReport{}, err
	}
	notifications, err := sources.Notifications.List(ctx, id)
	if err != nil {
		return OperationsReport{}, err
	}
	return OperationsReport{
		EquipmentID:       id,
		Activity:          events,
		Schedules:         schedules,
		Readings:          readings,
		OpenChecklists:    open,
		NotificationState: domain.SummarizeNotifications(notifications),
	}, nil
}

func (r *Reporter) AttentionRequired(ctx context.Context) ([]domain.Equipment, error) {
	items, err := r.repo.ListEquipment(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Equipment, 0)
	for _, item := range items {
		if item.State == domain.EquipmentAttention || item.State == domain.EquipmentRepairing {
			result = append(result, item)
		}
	}
	return result, nil
}

func ExplainAssessment(assessment domain.DriftAssessment) string {
	if assessment.Action == "accept" {
		return "recent readings are consistent with the configured baseline"
	}
	if assessment.Action == "review calibration" {
		return "average drift exceeds the configured review threshold"
	}
	return "reading spread requires another collection cycle before review"
}

type FleetAttentionSummary struct {
	Total          int      `json:"total"`
	NeedsAttention int      `json:"needs_attention"`
	Locations      []string `json:"locations"`
}

func BuildFleetAttentionSummary(items []domain.Equipment) FleetAttentionSummary {
	summary := FleetAttentionSummary{Total: len(items), Locations: []string{}}
	seen := map[string]bool{}
	for _, item := range items {
		if item.State != domain.EquipmentAttention && item.State != domain.EquipmentRepairing {
			continue
		}
		summary.NeedsAttention++
		if !seen[item.Location] {
			seen[item.Location] = true
			summary.Locations = append(summary.Locations, item.Location)
		}
	}
	return summary
}
