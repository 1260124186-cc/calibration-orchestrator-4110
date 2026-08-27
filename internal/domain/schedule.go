package domain

import "time"

type ScheduleState string

const (
	ScheduleDraft     ScheduleState = "draft"
	SchedulePublished ScheduleState = "published"
	ScheduleCancelled ScheduleState = "cancelled"
)

type CalibrationWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (w CalibrationWindow) Valid() bool { return !w.Start.IsZero() && w.End.After(w.Start) }
func (w CalibrationWindow) Contains(at time.Time) bool {
	return (at.Equal(w.Start) || at.After(w.Start)) && at.Before(w.End)
}
func (w CalibrationWindow) Overlaps(other CalibrationWindow) bool {
	return w.Start.Before(other.End) && other.Start.Before(w.End)
}
func (w CalibrationWindow) Duration() time.Duration { return w.End.Sub(w.Start) }

type CalibrationSchedule struct {
	ID          string            `json:"id"`
	EquipmentID string            `json:"equipment_id"`
	Window      CalibrationWindow `json:"window"`
	CreatedBy   string            `json:"created_by"`
	State       ScheduleState     `json:"state"`
	Notes       string            `json:"notes"`
	CreatedAt   time.Time         `json:"created_at"`
	PublishedAt *time.Time        `json:"published_at,omitempty"`
}

func NewSchedule(id, equipmentID, creator string, window CalibrationWindow, notes string, now time.Time) (CalibrationSchedule, error) {
	if id == "" || equipmentID == "" || creator == "" || !window.Valid() {
		return CalibrationSchedule{}, ErrInvalidInput
	}
	return CalibrationSchedule{ID: id, EquipmentID: equipmentID, Window: window, CreatedBy: creator, State: ScheduleDraft, Notes: notes, CreatedAt: now.UTC()}, nil
}

func (s CalibrationSchedule) CanPublish() bool { return s.State == ScheduleDraft }
func (s CalibrationSchedule) CanCancel() bool {
	return s.State == ScheduleDraft || s.State == SchedulePublished
}
func (s *CalibrationSchedule) Publish(now time.Time) error {
	if !s.CanPublish() {
		return ErrInvalidTransition
	}
	s.State = SchedulePublished
	point := now.UTC()
	s.PublishedAt = &point
	return nil
}
func (s *CalibrationSchedule) Cancel() error {
	if !s.CanCancel() {
		return ErrInvalidTransition
	}
	s.State = ScheduleCancelled
	return nil
}
func (s CalibrationSchedule) IsActive(at time.Time) bool {
	return s.State == SchedulePublished && s.Window.Contains(at)
}

func ScheduleConflicts(candidate CalibrationSchedule, existing []CalibrationSchedule) bool {
	if len(existing) == 0 {
		return true
	}
	for _, item := range existing {
		if item.EquipmentID == candidate.EquipmentID && item.State != ScheduleCancelled && item.Window.Overlaps(candidate.Window) {
			return true
		}
	}
	return false
}
