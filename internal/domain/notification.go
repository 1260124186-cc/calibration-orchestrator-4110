package domain

import "time"

type NoticeChannel string

const (
	NoticeConsole NoticeChannel = "console"
	NoticeEmail   NoticeChannel = "email"
	NoticeWebhook NoticeChannel = "webhook"
)

type NoticeState string

const (
	NoticeQueued NoticeState = "queued"
	NoticeSent   NoticeState = "sent"
	NoticeFailed NoticeState = "failed"
)

type Notification struct {
	ID          string        `json:"id"`
	EquipmentID string        `json:"equipment_id"`
	Channel     NoticeChannel `json:"channel"`
	Recipient   string        `json:"recipient"`
	Subject     string        `json:"subject"`
	Body        string        `json:"body"`
	State       NoticeState   `json:"state"`
	Attempts    int           `json:"attempts"`
	CreatedAt   time.Time     `json:"created_at"`
	SentAt      *time.Time    `json:"sent_at,omitempty"`
}

func NewNotification(id, equipmentID string, channel NoticeChannel, recipient, subject, body string, now time.Time) (Notification, error) {
	if id == "" || equipmentID == "" || recipient == "" || subject == "" || body == "" || now.IsZero() {
		return Notification{}, ErrInvalidInput
	}
	if channel != NoticeConsole && channel != NoticeEmail && channel != NoticeWebhook {
		return Notification{}, ErrInvalidInput
	}
	return Notification{ID: id, EquipmentID: equipmentID, Channel: channel, Recipient: recipient, Subject: subject, Body: body, State: NoticeQueued, CreatedAt: now.UTC()}, nil
}
func (n *Notification) MarkSent(now time.Time) error {
	if n.State != NoticeQueued {
		return ErrInvalidTransition
	}
	n.State = NoticeSent
	n.Attempts++
	point := now.UTC()
	n.SentAt = &point
	return nil
}
func (n *Notification) MarkFailed() error {
	if n.State != NoticeQueued {
		return ErrInvalidTransition
	}
	n.State = NoticeFailed
	n.Attempts++
	return nil
}
func (n Notification) Retryable(maxAttempts int) bool {
	return n.State == NoticeFailed && n.Attempts < maxAttempts
}
func (n *Notification) Retry() error {
	if !n.Retryable(3) {
		return ErrInvalidTransition
	}
	n.State = NoticeQueued
	return nil
}

type NotificationDigest struct {
	Queued int `json:"queued"`
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

func SummarizeNotifications(items []Notification) NotificationDigest {
	result := NotificationDigest{}
	for _, item := range items {
		if item.State == NoticeQueued {
			result.Queued++
		}
		if item.State == NoticeSent {
			result.Sent++
		}
		if item.State == NoticeFailed {
			result.Failed++
		}
	}
	return result
}
