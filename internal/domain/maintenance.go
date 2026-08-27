package domain

import "time"

type PlanState string

const (
	PlanReady      PlanState = "ready"
	PlanDispatched PlanState = "dispatched"
	PlanCompleted  PlanState = "completed"
)

type MaintenancePlan struct {
	ID           string     `json:"id"`
	EquipmentID  string     `json:"equipment_id"`
	Calibration  string     `json:"calibration_id"`
	Reason       string     `json:"reason"`
	Priority     int        `json:"priority"`
	State        PlanState  `json:"state"`
	Engineer     string     `json:"engineer,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	DispatchedAt *time.Time `json:"dispatched_at,omitempty"`
}

func NewMaintenancePlan(id, equipmentID, calibrationID, reason string, priority int, now time.Time) MaintenancePlan {
	return MaintenancePlan{ID: id, EquipmentID: equipmentID, Calibration: calibrationID, Reason: reason, Priority: priority, State: PlanReady, CreatedAt: now.UTC()}
}

func (p MaintenancePlan) CanDispatch() bool { return p.State == PlanReady }

func (p *MaintenancePlan) Dispatch(engineer string, now time.Time) {
	p.State, p.Engineer = PlanDispatched, engineer
	t := now.UTC()
	p.DispatchedAt = &t
}

func (p *MaintenancePlan) Complete() { p.State = PlanCompleted }
