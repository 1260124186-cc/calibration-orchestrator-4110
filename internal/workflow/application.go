package workflow

import (
	"calibration-orchestrator/internal/report"
	"calibration-orchestrator/internal/service"
	"calibration-orchestrator/internal/store"
)

type Application struct {
	Services   service.Services
	Dispatcher *Dispatcher
	Reporter   *report.Reporter
}

func NewApplication(repo store.Repository) Application {
	return Application{Services: service.NewServices(repo), Dispatcher: NewDefaultDispatcher(repo), Reporter: report.NewReporter(repo)}
}
