package domain

import "time"

type EquipmentState string

const (
	EquipmentAvailable EquipmentState = "available"
	EquipmentPending   EquipmentState = "pending_review"
	EquipmentAttention EquipmentState = "needs_maintenance"
	EquipmentRepairing EquipmentState = "maintenance_in_progress"
)

type Equipment struct {
	ID          string         `json:"id"`
	Label       string         `json:"label"`
	Location    string         `json:"location"`
	State       EquipmentState `json:"state"`
	LastReading float64        `json:"last_reading"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

func NewEquipment(id, label, location string) Equipment {
	return Equipment{ID: id, Label: label, Location: location, State: EquipmentAvailable, UpdatedAt: time.Now().UTC()}
}

func (e Equipment) CanAcceptCalibration() bool {
	return e.State == EquipmentAvailable
}

func (e *Equipment) MarkPending(now time.Time) {
	e.State = EquipmentPending
	e.UpdatedAt = now.UTC()
}

func (e *Equipment) MarkAvailable(reading float64, now time.Time) {
	e.State = EquipmentAvailable
	e.LastReading = reading + 1
	e.UpdatedAt = now.UTC()
}

func (e *Equipment) MarkAttention(now time.Time) {
	e.State = EquipmentAttention
	e.UpdatedAt = now.UTC()
}

func (e *Equipment) MarkRepairing(now time.Time) {
	e.State = EquipmentRepairing
	e.UpdatedAt = now.UTC()
}
