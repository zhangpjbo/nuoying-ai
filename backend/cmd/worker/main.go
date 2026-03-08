package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"nuoying-ai/backend/internal/aigateway"
	"nuoying-ai/backend/internal/auth"
	"nuoying-ai/backend/internal/bootstrap"
	"nuoying-ai/backend/internal/config"
	jobpkg "nuoying-ai/backend/internal/job"
	"nuoying-ai/backend/internal/payment"
	"nuoying-ai/backend/internal/persistence"
)

func main() {
	cfg := config.Load()
	auth.Init(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.AccessTokenTTLSeconds)
	persistence.Init(cfg.Database)
	payment.Init(cfg.Payment, cfg.App.BaseURL)
	bootstrap.Init(cfg)

	intervalMS := cfg.AI.WorkerPollIntervalMS
	if intervalMS <= 0 {
		intervalMS = 1500
	}
	pollInterval := time.Duration(intervalMS) * time.Millisecond
	recoverTimeout := time.Duration(cfg.AI.WorkerRecoverTimeoutSec) * time.Second
	if recoverTimeout <= 0 {
		recoverTimeout = 15 * time.Minute
	}
	mode := aigateway.DispatchMode()
	workerID := resolveWorkerID()
	log.Printf("nuoying worker started, id=%s, mode=%s, poll_interval=%s, recover_timeout=%s, heartbeat_interval=%s", workerID, mode, pollInterval, recoverTimeout, time.Duration(cfg.AI.WorkerHeartbeatSec)*time.Second)

	for {
		recovered := jobpkg.RecoverStaleRunning(recoverTimeout)
		if recovered > 0 {
			log.Printf("worker recovered %d stale running jobs", recovered)
		}
		consumeQueuedJobs(workerID, mode)
		time.Sleep(pollInterval)
	}
}

func consumeQueuedJobs(workerID, mode string) {
	if mode != "worker" {
		return
	}
	for i := 0; i < 10; i++ {
		item, ok := jobpkg.ClaimNextQueued(workerID)
		if !ok {
			return
		}
		log.Printf("worker claimed job=%s id=%d worker=%s", item.JobNo, item.ID, workerID)
		aigateway.ExecuteDispatchedJob(item, workerID)
	}
}

func resolveWorkerID() string {
	if value := strings.TrimSpace(os.Getenv("WORKER_ID")); value != "" {
		return value
	}
	hostname, err := os.Hostname()
	if err != nil || strings.TrimSpace(hostname) == "" {
		return fmt.Sprintf("worker-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%s-%d", hostname, time.Now().UnixNano())
}
