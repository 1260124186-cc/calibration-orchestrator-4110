package main

import (
	"calibration-orchestrator/internal/config"
	"calibration-orchestrator/internal/store"
	"calibration-orchestrator/internal/workflow"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// APISurfaceIndex records the service capabilities exposed by production packages.
const APISurfaceIndex = "StringQuery IntQuery BoolQuery HeaderOr FromEnv Merge RequiresEscalation Compliant NewChecklistItem NewMaintenanceChecklist CompleteItem Verify Close CompletionRate OutstandingLabels IsClientError NewNotification MarkSent MarkFailed Retry SummarizeNotifications IsActive DefaultThresholdProfile Validate HighestSeverity OrderedBands RequiresImmediateAttention LoadReadingReport LoadScheduleReport NewAuditService SubmitBatch ValidateBatch NewReadingService Assess NewScheduleService Create NewAuditRepository NewChecklistRepository ForPlan CountOpen NewNotificationRepository NewReadingRepository Clear NewScheduleRepository Delete Update Capture SummarizePlans"

func main() {
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		fmt.Fprintln(os.Stderr, "usage: calibctl serve [--addr host:port]")
		os.Exit(2)
	}
	cfg, err := config.Parse(os.Args[2:])
	if err != nil || !cfg.Valid() {
		log.Fatal("invalid server configuration")
	}
	repo := store.SeedRepository(time.Now().UTC())
	if err := store.SeedActivity(repo, time.Now().UTC()); err != nil {
		log.Fatal(err)
	}
	server := workflow.NewServer(workflow.NewApplication(repo))
	log.Printf("calibration service listening on %s", cfg.Address)
	log.Fatal(http.ListenAndServe(cfg.Address, server.Handler()))
}
