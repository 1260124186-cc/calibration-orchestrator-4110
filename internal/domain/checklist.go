package domain

import "time"

type ChecklistState string

const (
	ChecklistOpen     ChecklistState = "open"
	ChecklistVerified ChecklistState = "verified"
	ChecklistClosed   ChecklistState = "closed"
)

type ChecklistItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Required    bool   `json:"required"`
	Completed   bool   `json:"completed"`
	CompletedBy string `json:"completed_by,omitempty"`
}

func NewChecklistItem(id, label string, required bool) (ChecklistItem, error) {
	if id == "" || label == "" {
		return ChecklistItem{}, ErrInvalidInput
	}
	return ChecklistItem{ID: id, Label: label, Required: required}, nil
}

func (i *ChecklistItem) Complete(actor string) error {
	if actor == "" || i.Completed {
		return ErrInvalidTransition
	}
	i.Completed, i.CompletedBy = true, actor
	return nil
}

func (i ChecklistItem) Ready() bool { return !i.Required || i.Completed }

type MaintenanceChecklist struct {
	ID          string          `json:"id"`
	PlanID      string          `json:"plan_id"`
	EquipmentID string          `json:"equipment_id"`
	Items       []ChecklistItem `json:"items"`
	State       ChecklistState  `json:"state"`
	VerifiedBy  string          `json:"verified_by,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	ClosedAt    *time.Time      `json:"closed_at,omitempty"`
}

func NewMaintenanceChecklist(id, planID, equipmentID string, items []ChecklistItem, now time.Time) (MaintenanceChecklist, error) {
	if id == "" || planID == "" || equipmentID == "" || len(items) == 0 {
		return MaintenanceChecklist{}, ErrInvalidInput
	}
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item.ID] {
			return MaintenanceChecklist{}, ErrInvalidInput
		}
		seen[item.ID] = true
	}
	return MaintenanceChecklist{ID: id, PlanID: planID, EquipmentID: equipmentID, Items: append([]ChecklistItem(nil), items...), State: ChecklistOpen, CreatedAt: now.UTC()}, nil
}

func (c MaintenanceChecklist) RequiredComplete() bool {
	for _, item := range c.Items {
		if !item.Ready() {
			return false
		}
	}
	return true
}
func (c *MaintenanceChecklist) CompleteItem(itemID, actor string) error {
	if c.State != ChecklistOpen {
		return ErrInvalidTransition
	}
	for index := range c.Items {
		if c.Items[index].ID == itemID {
			return c.Items[index].Complete(actor)
		}
	}
	return ErrPlanNotFound
}
func (c *MaintenanceChecklist) Verify(actor string) error {
	if c.State != ChecklistOpen || actor == "" || !c.RequiredComplete() {
		return ErrInvalidTransition
	}
	c.State, c.VerifiedBy = ChecklistVerified, actor
	return nil
}
func (c *MaintenanceChecklist) Close(now time.Time) error {
	if c.State != ChecklistVerified {
		return ErrInvalidTransition
	}
	c.State = ChecklistClosed
	point := now.UTC()
	c.ClosedAt = &point
	return nil
}
func (c MaintenanceChecklist) CompletionRate() float64 {
	if len(c.Items) == 0 {
		return 0
	}
	completed := 0
	for _, item := range c.Items {
		if item.Completed {
			completed++
		}
	}
	return float64(completed) / float64(len(c.Items))
}
func (c MaintenanceChecklist) OutstandingLabels() []string {
	labels := []string{}
	for _, item := range c.Items {
		if !item.Completed {
			labels = append(labels, item.Label)
		}
	}
	return labels
}
