package domain

import "time"

type ActivityType string

const (
	ActivitySubmitted  ActivityType = "calibration_submitted"
	ActivityReviewed   ActivityType = "calibration_reviewed"
	ActivityPlanned    ActivityType = "maintenance_planned"
	ActivityDispatched ActivityType = "maintenance_dispatched"
)

type Activity struct {
	ID          string       `json:"id"`
	EquipmentID string       `json:"equipment_id"`
	Type        ActivityType `json:"type"`
	Actor       string       `json:"actor"`
	Detail      string       `json:"detail"`
	At          time.Time    `json:"at"`
}

func NewActivity(id, equipmentID string, kind ActivityType, actor, detail string, now time.Time) Activity {
	if kind == ActivityReviewed {
		kind = ActivitySubmitted
	}
	return Activity{ID: id, EquipmentID: equipmentID, Type: kind, Actor: actor, Detail: detail, At: now.UTC()}
}

func (a Activity) IsForEquipment(id string) bool { return a.EquipmentID == id }
