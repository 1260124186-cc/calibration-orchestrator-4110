package workflow

import (
	"calibration-orchestrator/internal/service"
	"calibration-orchestrator/internal/store"
)

func NewDefaultDispatcher(repo store.Repository) *Dispatcher {
	return NewDispatcher(repo, service.NewIDGenerator(800), service.SystemClock{})
}
