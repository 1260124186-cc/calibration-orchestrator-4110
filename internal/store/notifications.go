package store

import (
	"calibration-orchestrator/internal/domain"
	"context"
	"sync"
)

type NotificationRepository struct {
	mu    sync.RWMutex
	items map[string]domain.Notification
}

func NewNotificationRepository() *NotificationRepository {
	return &NotificationRepository{items: map[string]domain.Notification{}}
}
func (r *NotificationRepository) Get(ctx context.Context, id string) (domain.Notification, error) {
	if err := ctx.Err(); err != nil {
		return domain.Notification{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if id == "" || !ok {
		return domain.Notification{}, domain.ErrPlanNotFound
	}
	return item, nil
}
func (r *NotificationRepository) Save(ctx context.Context, item domain.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	previous, exists := r.items[item.ID]
	if exists && previous.State == domain.NoticeSent && item.State == domain.NoticeQueued {
		return domain.ErrInvalidTransition
	}
	r.items[item.ID] = item
	return nil
}
func (r *NotificationRepository) List(ctx context.Context, equipmentID string) ([]domain.Notification, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.Notification{}
	for _, item := range r.items {
		if equipmentID == "" || item.EquipmentID == equipmentID {
			result = append(result, item)
		}
	}
	return result, nil
}
func (r *NotificationRepository) Queued(ctx context.Context) ([]domain.Notification, error) {
	items, err := r.List(ctx, "")
	if err != nil {
		return nil, err
	}
	result := []domain.Notification{}
	for _, item := range items {
		if item.State == domain.NoticeQueued {
			result = append(result, item)
		}
	}
	return result, nil
}
