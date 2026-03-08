package aigwsvc

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/config"
	jobpkg "nuoying-ai/backend/internal/job"
	"nuoying-ai/backend/internal/persistence"
)

type KeySnapshot struct {
	Alias                string    `json:"alias"`
	Provider             string    `json:"provider"`
	Group                string    `json:"group"`
	Status               string    `json:"status"`
	ModelAllowlist       []string  `json:"model_allowlist"`
	SoftConcurrencyLimit int       `json:"soft_concurrency_limit"`
	Inflight             int       `json:"inflight"`
	SuccessCount         int       `json:"success_count"`
	FailureCount         int       `json:"failure_count"`
	RateLimitCount       int       `json:"rate_limit_count"`
	TimeoutCount         int       `json:"timeout_count"`
	AvgLatencyMS         int64     `json:"avg_latency_ms"`
	CooldownUntil        time.Time `json:"cooldown_until,omitempty"`
	LastSelectedAt       time.Time `json:"last_selected_at,omitempty"`
	LastError            string    `json:"last_error,omitempty"`
}

type JobSnapshot struct {
	JobID         int64     `json:"job_id"`
	JobNo         string    `json:"job_no"`
	UserID        int64     `json:"user_id"`
	QueueTier     string    `json:"queue_tier"`
	ModelTarget   string    `json:"model_target"`
	AssignedKey   string    `json:"assigned_key"`
	Status        string    `json:"status"`
	AttemptCount  int       `json:"attempt_count"`
	CreatedAt     time.Time `json:"created_at"`
	StartedAt     time.Time `json:"started_at,omitempty"`
	FinishedAt    time.Time `json:"finished_at,omitempty"`
	LockedAt      time.Time `json:"locked_at,omitempty"`
	WorkerID      string    `json:"worker_id,omitempty"`
	EstimatedCost string    `json:"estimated_cost"`
	LastError     string    `json:"last_error,omitempty"`
}

type SchedulerMetrics struct {
	Provider          string `json:"provider"`
	Enabled           bool   `json:"enabled"`
	TotalKeys         int    `json:"total_keys"`
	ReadyKeys         int    `json:"ready_keys"`
	CoolingKeys       int    `json:"cooling_keys"`
	TotalInflight     int    `json:"total_inflight"`
	RunningJobs       int    `json:"running_jobs"`
	FinishedJobs      int    `json:"finished_jobs"`
	FailedJobs        int    `json:"failed_jobs"`
	RecoveredJobs     int    `json:"recovered_jobs"`
	RecoveredAttempts int    `json:"recovered_attempts"`
	CompensationCount int    `json:"compensation_count"`
	RefundedPoints    int    `json:"refunded_points"`
}

type Overview struct {
	Scheduler     SchedulerMetrics     `json:"scheduler"`
	Keys          []KeySnapshot        `json:"keys"`
	Jobs          []JobSnapshot        `json:"jobs"`
	Attempts      []AttemptRecord      `json:"attempts"`
	Compensations []CompensationRecord `json:"compensations"`
}

type DispatchResult struct {
	QueueTier   string `json:"queue_tier"`
	ModelTarget string `json:"model_target"`
	AssignedKey string `json:"assigned_key"`
}

type keyRuntime struct {
	alias                string
	provider             string
	group                string
	modelAllowlist       []string
	softConcurrencyLimit int
	inflight             int
	successCount         int
	failureCount         int
	rateLimitCount       int
	timeoutCount         int
	totalLatencyMS       int64
	completedCount       int64
	cooldownUntil        time.Time
	lastSelectedAt       time.Time
	lastError            string
}

type jobRuntime struct {
	JobSnapshot
	statusTerminal bool
}

type Service struct {
	mu                sync.Mutex
	baseConfig        config.AIConfig
	runtimeConfigPath string
	runtimeConfig     RuntimeConfig
	enabled           bool
	provider          string
	previewModel      string
	hdModel           string
	cooldownSeconds   int64
	dispatchMode      string
	workerHeartbeat   time.Duration
	modelCatalog      ModelCatalog
	keys              map[string]*keyRuntime
	jobs              map[int64]*jobRuntime
	attempts          []AttemptRecord
	compensations     []CompensationRecord
}

func New(cfg config.AIConfig) Service {
	service := Service{
		baseConfig:        cfg,
		runtimeConfigPath: strings.TrimSpace(cfg.RuntimeConfigPath),
		keys:              map[string]*keyRuntime{},
		jobs:              map[int64]*jobRuntime{},
		attempts:          []AttemptRecord{},
		compensations:     []CompensationRecord{},
	}
	runtimeCfg := LoadRuntimeConfig(cfg)
	service.applyRuntimeConfig(runtimeCfg)
	return service
}

func (s *Service) GetRuntimeConfig() RuntimeConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runtimeConfig.DeepCopy()
}

func (s *Service) UpdateRuntimeConfig(next RuntimeConfig) (RuntimeConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := strings.TrimSpace(s.runtimeConfigPath)
	if path == "" {
		path = "config/ai-runtime.json"
		s.runtimeConfigPath = path
	}
	normalized, err := SaveRuntimeConfig(path, next, s.baseConfig)
	if err != nil {
		return RuntimeConfig{}, err
	}
	s.applyRuntimeConfig(normalized)
	return s.runtimeConfig.DeepCopy(), nil
}

func (s *Service) applyRuntimeConfig(runtimeCfg RuntimeConfig) {
	previousKeys := s.keys
	s.runtimeConfig = runtimeCfg.DeepCopy()
	s.enabled = runtimeCfg.Enabled
	s.provider = fallback(runtimeCfg.DefaultProvider, s.baseConfig.Provider)
	if s.provider == "" && len(runtimeCfg.Providers) > 0 {
		s.provider = runtimeCfg.Providers[0].ID
	}
	s.cooldownSeconds = runtimeCfg.CooldownSeconds
	if s.cooldownSeconds <= 0 {
		s.cooldownSeconds = s.baseConfig.CooldownSeconds
	}
	s.dispatchMode = strings.ToLower(strings.TrimSpace(s.baseConfig.DispatchMode))
	if s.dispatchMode == "" {
		s.dispatchMode = "inline"
	}
	s.workerHeartbeat = time.Duration(s.baseConfig.WorkerHeartbeatSec) * time.Second
	if s.workerHeartbeat <= 0 {
		s.workerHeartbeat = 20 * time.Second
	}
	s.modelCatalog = runtimeCfg.ToModelCatalog()
	s.previewModel = fallback(ResolveModelName(s.modelCatalog, s.provider, "preview", s.baseConfig.PreviewModel), fallback(s.baseConfig.PreviewModel, "gpt-image-1"))
	s.hdModel = fallback(ResolveModelName(s.modelCatalog, s.provider, "hd", s.baseConfig.HDModel), fallback(s.baseConfig.HDModel, s.previewModel))
	s.keys = map[string]*keyRuntime{}

	defaultConcurrency := maxInt(s.baseConfig.SoftConcurrencyPerKey, 1)
	for _, provider := range runtimeCfg.Providers {
		if !provider.Enabled {
			continue
		}
		trialModels := providerModelNames(provider, "trial")
		paidModels := providerModelNames(provider, "paid")
		for _, key := range provider.TrialKeys {
			if !key.Enabled {
				continue
			}
			s.upsertRuntimeKey(previousKeys, provider.ID, "trial", key, trialModels, defaultConcurrency)
		}
		for _, key := range provider.PaidKeys {
			if !key.Enabled {
				continue
			}
			s.upsertRuntimeKey(previousKeys, provider.ID, "paid", key, paidModels, defaultConcurrency)
		}
	}
}

func (s *Service) upsertRuntimeKey(previous map[string]*keyRuntime, providerID, group string, key RuntimeKeyConfig, fallbackModels []string, defaultConcurrency int) {
	alias := runtimeKeyAlias(providerID, group, key.Alias)
	allowlist := normalizeStringList(key.ModelAllowlist)
	if len(allowlist) == 0 {
		allowlist = append([]string{}, fallbackModels...)
	}
	entry := &keyRuntime{
		alias:                alias,
		provider:             providerID,
		group:                group,
		modelAllowlist:       allowlist,
		softConcurrencyLimit: maxInt(key.SoftConcurrencyLimit, defaultConcurrency),
	}
	if previousItem, ok := previous[alias]; ok {
		entry.inflight = previousItem.inflight
		entry.successCount = previousItem.successCount
		entry.failureCount = previousItem.failureCount
		entry.rateLimitCount = previousItem.rateLimitCount
		entry.timeoutCount = previousItem.timeoutCount
		entry.totalLatencyMS = previousItem.totalLatencyMS
		entry.completedCount = previousItem.completedCount
		entry.cooldownUntil = previousItem.cooldownUntil
		entry.lastSelectedAt = previousItem.lastSelectedAt
		entry.lastError = previousItem.lastError
	}
	if persistence.Enabled() {
		loadPersistedKeyRuntime(entry)
		ensureKeyRuntimeRecord(entry)
	}
	s.keys[alias] = entry
}

func providerModelNames(provider RuntimeProviderConfig, queueTier string) []string {
	result := make([]string, 0, len(provider.Models))
	for _, model := range provider.Models {
		if len(model.QueueTiers) > 0 && !containsString(model.QueueTiers, queueTier) {
			continue
		}
		result = append(result, model.ModelName)
	}
	if len(result) == 0 {
		for _, model := range provider.Models {
			result = append(result, model.ModelName)
		}
	}
	return uniqueStrings(result)
}

func runtimeKeyAlias(providerID, group, alias string) string {
	return fmt.Sprintf("%s:%s:%s", strings.TrimSpace(providerID), strings.TrimSpace(group), strings.TrimSpace(alias))
}

func (s *Service) SubmitJob(userID int64, item jobpkg.Item) DispatchResult {
	s.mu.Lock()

	queueTier := resolveQueueTier(item)
	providerID, modelTarget := s.resolveProviderAndModelTarget(item)
	assignedKey := s.selectKey(providerID, queueTier, modelTarget)
	now := time.Now()
	dispatch := DispatchResult{QueueTier: queueTier, ModelTarget: modelTarget, AssignedKey: assignedKey}

	state, ok := s.jobs[item.ID]
	if !ok {
		state = &jobRuntime{JobSnapshot: JobSnapshot{JobID: item.ID, JobNo: item.JobNo, UserID: userID, CreatedAt: item.CreatedAt}}
		s.jobs[item.ID] = state
	}
	state.QueueTier = queueTier
	state.ModelTarget = modelTarget
	state.AssignedKey = assignedKey
	state.Status = normalizeJobStatus(item.Status)
	state.EstimatedCost = estimateCost(queueTier, modelTarget)
	if s.dispatchMode == "worker" {
		s.mu.Unlock()
		jobpkg.SetDispatchMeta(item.ID, queueTier, modelTarget, assignedKey)
		jobpkg.SetExecutionMeta(item.ID, ProtocolOpenAICompatible, false)
		return dispatch
	}
	state.AttemptCount++
	if state.StartedAt.IsZero() {
		state.StartedAt = now
	}
	if key := s.keys[assignedKey]; key != nil {
		key.inflight++
		key.lastSelectedAt = now
		markKeySelected(key, now)
	}
	s.attempts = append([]AttemptRecord{{
		AttemptNo: state.AttemptCount,
		JobID:     item.ID,
		JobNo:     item.JobNo,
		UserID:    userID,
		Provider:  providerID,
		KeyAlias:  assignedKey,
		QueueTier: queueTier,
		ModelName: modelTarget,
		Status:    "running",
		StartedAt: now,
	}}, s.attempts...)
	if len(s.attempts) > 40 {
		s.attempts = s.attempts[:40]
	}
	s.mu.Unlock()
	jobpkg.SetDispatchMeta(item.ID, queueTier, modelTarget, assignedKey)
	jobpkg.SetExecutionMeta(item.ID, ProtocolOpenAICompatible, true)
	if markedItem, ok := jobpkg.MarkAttemptStarted(item.ID); ok {
		item = markedItem
	}
	freshItem, ok := jobpkg.Get(item.ID)
	if !ok {
		return dispatch
	}
	s.startRealJobExecution(freshItem, providerID, modelTarget, assignedKey, "")

	return dispatch
}

func (s *Service) DispatchMode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dispatchMode
}

func (s *Service) ExecuteDispatchedJob(item jobpkg.Item, workerID string) {
	s.mu.Lock()
	providerID, modelTarget := s.resolveProviderAndModelTarget(item)
	queueTier := resolveQueueTier(item)
	assignedKey := item.CurrentKeyAlias
	if strings.TrimSpace(assignedKey) == "" || strings.EqualFold(strings.TrimSpace(assignedKey), "unassigned") {
		assignedKey = s.selectKey(providerID, queueTier, modelTarget)
	}
	now := time.Now()
	state, ok := s.jobs[item.ID]
	if !ok {
		state = &jobRuntime{JobSnapshot: JobSnapshot{JobID: item.ID, JobNo: item.JobNo, UserID: item.UserID, CreatedAt: item.CreatedAt}}
		s.jobs[item.ID] = state
	}
	state.QueueTier = queueTier
	state.ModelTarget = modelTarget
	state.AssignedKey = assignedKey
	state.Status = "running"
	state.AttemptCount++
	item.AttemptCount = state.AttemptCount
	state.EstimatedCost = estimateCost(queueTier, modelTarget)
	if state.StartedAt.IsZero() {
		state.StartedAt = now
	}
	if key := s.keys[assignedKey]; key != nil {
		key.inflight++
		key.lastSelectedAt = now
		markKeySelected(key, now)
	}
	s.attempts = append([]AttemptRecord{{
		AttemptNo: state.AttemptCount,
		JobID:     item.ID,
		JobNo:     item.JobNo,
		UserID:    item.UserID,
		Provider:  providerID,
		KeyAlias:  assignedKey,
		QueueTier: queueTier,
		ModelName: modelTarget,
		Status:    "running",
		StartedAt: now,
	}}, s.attempts...)
	if len(s.attempts) > 40 {
		s.attempts = s.attempts[:40]
	}
	s.mu.Unlock()
	jobpkg.SetDispatchMeta(item.ID, queueTier, modelTarget, assignedKey)
	jobpkg.SetExecutionMeta(item.ID, ProtocolOpenAICompatible, true)
	if markedItem, ok := jobpkg.MarkAttemptStarted(item.ID); ok {
		item = markedItem
	}
	freshItem, ok := jobpkg.Get(item.ID)
	if !ok {
		jobpkg.ReleaseClaim(item.ID)
		return
	}
	s.startRealJobExecution(freshItem, providerID, modelTarget, assignedKey, workerID)
}

func (s *Service) SyncJob(item jobpkg.Item) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.jobs[item.ID]
	if !ok || state.statusTerminal {
		return
	}
	nextStatus := normalizeJobStatus(item.Status)
	state.Status = nextStatus
	if nextStatus != "succeeded" && nextStatus != "failed" {
		return
	}

	state.statusTerminal = true
	state.FinishedAt = time.Now()
	policy := FailurePolicy{}
	if nextStatus == "failed" {
		policy = ClassifyFailure(item.StageText)
	}
	key := s.keys[state.AssignedKey]
	if key != nil {
		if key.inflight > 0 {
			key.inflight--
		}
		key.completedCount++
		attemptStartedAt := item.StartedAt
		if attemptStartedAt.IsZero() {
			attemptStartedAt = state.StartedAt
		}
		for index := range s.attempts {
			if s.attempts[index].JobID != item.ID || !s.attempts[index].FinishedAt.IsZero() {
				continue
			}
			if !s.attempts[index].StartedAt.IsZero() {
				attemptStartedAt = s.attempts[index].StartedAt
			}
			break
		}
		latencyMS := state.FinishedAt.Sub(attemptStartedAt).Milliseconds()
		if latencyMS < 0 {
			latencyMS = 0
		}
		key.totalLatencyMS += latencyMS
		if nextStatus == "succeeded" {
			key.successCount++
			persistKeyCompletion(key, true, "", "", time.Time{}, latencyMS)
		} else {
			key.failureCount++
			key.lastError = item.StageText
			switch policy.Code {
			case ErrorCodeRateLimited:
				key.rateLimitCount++
			case ErrorCodeTimeout:
				key.timeoutCount++
			}
			cooldownUntil := time.Time{}
			if policy.CooldownKey && s.cooldownSeconds > 0 {
				cooldownUntil = time.Now().Add(time.Duration(s.cooldownSeconds) * time.Second)
				key.cooldownUntil = cooldownUntil
			}
			persistKeyCompletion(key, false, policy.Code, item.StageText, cooldownUntil, latencyMS)
		}
	}

	if nextStatus == "failed" {
		state.LastError = item.StageText
	}
	s.finishLatestAttempt(item, nextStatus, policy)
	jobpkg.ReleaseClaim(item.ID)

	if nextStatus == "failed" && policy.RefundPoints && item.UsePoints {
		refundPoints := estimateRefundPoints(item)
		if refundPoints > 0 {
			compensation := CompensationRecord{
				JobID:        item.ID,
				JobNo:        item.JobNo,
				UserID:       item.UserID,
				RefundPoints: refundPoints,
				Reason:       "AI generation failed, points refunded",
				CreatedAt:    time.Now(),
			}
			s.compensations = append([]CompensationRecord{compensation}, s.compensations...)
			if len(s.compensations) > 40 {
				s.compensations = s.compensations[:40]
			}
			persistCompensation(compensation, state.AttemptCount)
			s.markAttemptCompensated(item.ID, state.AttemptCount)
		}
	}
}

func (s *Service) SyncRetry(item jobpkg.Item, policy FailurePolicy) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.jobs[item.ID]
	if !ok || state.statusTerminal {
		return
	}
	state.Status = "queued"
	state.LastError = item.ErrorMessage
	finishedAt := time.Now()

	for index := range s.attempts {
		if s.attempts[index].JobID != item.ID {
			continue
		}
		if !s.attempts[index].FinishedAt.IsZero() {
			continue
		}
		s.attempts[index].Status = "failed"
		s.attempts[index].ErrorCode = policy.Code
		s.attempts[index].ErrorMessage = item.ErrorMessage
		s.attempts[index].Retryable = policy.Retryable
		s.attempts[index].FinishedAt = finishedAt
		key := s.keys[s.attempts[index].KeyAlias]
		if key != nil {
			if key.inflight > 0 {
				key.inflight--
			}
			key.completedCount++
			latencyMS := finishedAt.Sub(s.attempts[index].StartedAt).Milliseconds()
			key.totalLatencyMS += latencyMS
			key.failureCount++
			key.lastError = item.ErrorMessage
			switch policy.Code {
			case ErrorCodeRateLimited:
				key.rateLimitCount++
			case ErrorCodeTimeout:
				key.timeoutCount++
			}
			cooldownUntil := time.Time{}
			if policy.CooldownKey && s.cooldownSeconds > 0 {
				cooldownUntil = finishedAt.Add(time.Duration(s.cooldownSeconds) * time.Second)
				key.cooldownUntil = cooldownUntil
			}
			persistKeyCompletion(key, false, policy.Code, item.ErrorMessage, cooldownUntil, latencyMS)
		}
		return
	}
}

func (s *Service) BuildOverview(userID int64) Overview {
	s.mu.Lock()
	defer s.mu.Unlock()

	if persistence.Enabled() {
		s.refreshPersistedKeyRuntime()
	}

	metrics := SchedulerMetrics{Provider: s.provider, Enabled: s.enabled, TotalKeys: len(s.keys)}
	now := time.Now()
	keys := make([]KeySnapshot, 0, len(s.keys))
	for _, item := range s.keys {
		status := "ready"
		if item.cooldownUntil.After(now) {
			status = "cooling"
			metrics.CoolingKeys++
		} else {
			metrics.ReadyKeys++
		}
		metrics.TotalInflight += item.inflight
		keys = append(keys, KeySnapshot{Alias: item.alias, Provider: item.provider, Group: item.group, Status: status, ModelAllowlist: append([]string{}, item.modelAllowlist...), SoftConcurrencyLimit: item.softConcurrencyLimit, Inflight: item.inflight, SuccessCount: item.successCount, FailureCount: item.failureCount, RateLimitCount: item.rateLimitCount, TimeoutCount: item.timeoutCount, AvgLatencyMS: averageLatency(item), CooldownUntil: item.cooldownUntil, LastSelectedAt: item.lastSelectedAt, LastError: item.lastError})
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Group == keys[j].Group {
			return keys[i].Alias < keys[j].Alias
		}
		return keys[i].Group < keys[j].Group
	})

	if persistence.Enabled() {
		stats := jobpkg.GetStats(jobpkg.StatsFilter{UserID: userID, GroupLimit: maxInt(len(keys), 10)})
		metrics.RunningJobs = int(stats.JobQueued + stats.JobRunning)
		metrics.FinishedJobs = int(stats.JobSucceeded)
		metrics.FailedJobs = int(stats.JobFailed)
		metrics.RecoveredJobs = int(stats.JobRecovered)
		metrics.RecoveredAttempts = int(stats.AttemptRecovered)
		for index := range keys {
			for _, item := range stats.KeyAliases {
				if !strings.EqualFold(keys[index].Alias, item.Name) {
					continue
				}
				keys[index].SuccessCount = int(item.AttemptSucceeded)
				keys[index].FailureCount = int(item.AttemptFailed)
				keys[index].RateLimitCount = int(item.AttemptRateLimited)
				keys[index].TimeoutCount = int(item.AttemptTimeout)
				keys[index].AvgLatencyMS = item.AvgAttemptLatencyMS
				break
			}
		}

		persistedJobs := jobpkg.ListOverviewJobs(userID, 12)
		jobs := make([]JobSnapshot, 0, len(persistedJobs))
		for _, item := range persistedJobs {
			jobs = append(jobs, JobSnapshot{
				JobID:         item.ID,
				JobNo:         item.JobNo,
				UserID:        item.UserID,
				QueueTier:     resolveQueueTier(item),
				ModelTarget:   item.ModelTarget,
				AssignedKey:   item.CurrentKeyAlias,
				Status:        normalizeJobStatus(item.Status),
				AttemptCount:  item.AttemptCount,
				CreatedAt:     item.CreatedAt,
				StartedAt:     item.StartedAt,
				FinishedAt:    item.FinishedAt,
				LockedAt:      item.LockedAt,
				WorkerID:      item.WorkerID,
				EstimatedCost: estimateCost(resolveQueueTier(item), item.ModelTarget),
				LastError:     item.ErrorMessage,
			})
		}

		persistedAttempts := jobpkg.ListOverviewAttempts(userID, 12)
		attempts := make([]AttemptRecord, 0, len(persistedAttempts))
		for _, item := range persistedAttempts {
			attempts = append(attempts, AttemptRecord{
				AttemptNo:    item.AttemptNo,
				JobID:        item.JobID,
				JobNo:        item.JobNo,
				UserID:       item.UserID,
				Provider:     item.Provider,
				KeyAlias:     item.KeyAlias,
				QueueTier:    item.QueueTier,
				ModelName:    item.ModelName,
				Status:       item.Status,
				ErrorCode:    item.ProviderErrorCode,
				ErrorMessage: item.ProviderErrorMessage,
				Retryable:    item.ProviderErrorCode == ErrorCodeRateLimited || item.ProviderErrorCode == ErrorCodeTimeout || item.ProviderErrorCode == ErrorCodeUpstream5xx,
				StartedAt:    item.StartedAt,
				Compensated:  item.Compensated,
				Recovered:    item.Recovered,
				FinishedAt:   item.FinishedAt,
			})
		}

		compensations := listPersistedCompensations(userID, 12)
		for _, item := range compensations {
			metrics.CompensationCount++
			metrics.RefundedPoints += item.RefundPoints
		}
		return Overview{Scheduler: metrics, Keys: keys, Jobs: jobs, Attempts: attempts, Compensations: compensations}
	}

	jobs := make([]JobSnapshot, 0, len(s.jobs))
	for _, item := range s.jobs {
		if userID > 0 && item.UserID != userID {
			continue
		}
		jobs = append(jobs, item.JobSnapshot)
		switch item.Status {
		case "queued", "running":
			metrics.RunningJobs++
		case "succeeded":
			metrics.FinishedJobs++
		case "failed":
			metrics.FailedJobs++
		}
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].CreatedAt.After(jobs[j].CreatedAt) })
	if len(jobs) > 12 {
		jobs = jobs[:12]
	}

	attempts := make([]AttemptRecord, 0, len(s.attempts))
	for _, item := range s.attempts {
		if userID > 0 && item.UserID != userID {
			continue
		}
		attempts = append(attempts, item)
		if len(attempts) >= 12 {
			break
		}
	}

	compensations := make([]CompensationRecord, 0, len(s.compensations))
	for _, item := range s.compensations {
		if userID > 0 && item.UserID != userID {
			continue
		}
		compensations = append(compensations, item)
		metrics.CompensationCount++
		metrics.RefundedPoints += item.RefundPoints
		if len(compensations) >= 12 {
			break
		}
	}

	return Overview{Scheduler: metrics, Keys: keys, Jobs: jobs, Attempts: attempts, Compensations: compensations}
}

func (s *Service) resolveProviderAndModelTarget(item jobpkg.Item) (string, string) {
	providerID := s.provider
	queueTier := resolveQueueTier(item)
	alias := "hd"
	fallbackModel := s.hdModel
	if strings.EqualFold(strings.TrimSpace(item.JobType), "preview") {
		alias = "preview"
		fallbackModel = s.previewModel
	}

	for _, provider := range s.runtimeConfig.Providers {
		if !provider.Enabled {
			continue
		}
		modelName := ResolveModelName(s.modelCatalog, provider.ID, alias, "")
		if modelName == "" {
			continue
		}
		if s.hasMatchingKey(provider.ID, queueTier, modelName) {
			return provider.ID, modelName
		}
	}
	return providerID, ResolveModelName(s.modelCatalog, providerID, alias, fallbackModel)
}

func (s *Service) hasMatchingKey(providerID, queueTier, modelTarget string) bool {
	for _, item := range s.keys {
		if !strings.EqualFold(item.provider, strings.TrimSpace(providerID)) {
			continue
		}
		if item.group != queueTier {
			continue
		}
		if containsString(item.modelAllowlist, modelTarget) {
			return true
		}
	}
	return false
}

func (s *Service) selectKey(providerID, queueTier, modelTarget string) string {
	if persistence.Enabled() {
		s.refreshPersistedKeyRuntime()
	}
	preferred := make([]*keyRuntime, 0)
	fallbackKeys := make([]*keyRuntime, 0)
	now := time.Now()
	for _, item := range s.keys {
		if strings.TrimSpace(providerID) != "" && !strings.EqualFold(item.provider, providerID) {
			continue
		}
		if !containsString(item.modelAllowlist, modelTarget) {
			continue
		}
		if item.group == queueTier {
			preferred = append(preferred, item)
		}
		fallbackKeys = append(fallbackKeys, item)
	}
	if item := pickKey(preferred, now); item != nil {
		return item.alias
	}
	if item := pickKey(fallbackKeys, now); item != nil {
		return item.alias
	}
	for alias, item := range s.keys {
		if strings.TrimSpace(providerID) == "" || strings.EqualFold(item.provider, providerID) {
			return alias
		}
	}
	return "unassigned"
}

func (s *Service) finishLatestAttempt(item jobpkg.Item, status string, policy FailurePolicy) {
	finishedAt := item.FinishedAt
	if finishedAt.IsZero() {
		finishedAt = item.UpdatedAt
	}
	if finishedAt.IsZero() {
		finishedAt = time.Now()
	}
	for index := range s.attempts {
		if s.attempts[index].JobID != item.ID {
			continue
		}
		if s.attempts[index].FinishedAt.IsZero() {
			s.attempts[index].Status = status
			if status == "failed" {
				s.attempts[index].ErrorCode = policy.Code
				s.attempts[index].ErrorMessage = item.StageText
				s.attempts[index].Retryable = policy.Retryable
			} else {
				s.attempts[index].ErrorCode = ""
				s.attempts[index].ErrorMessage = ""
				s.attempts[index].Retryable = false
			}
			s.attempts[index].FinishedAt = finishedAt
			return
		}
	}
}

func (s *Service) markAttemptCompensated(jobID int64, attemptNo int) {
	for index := range s.attempts {
		if s.attempts[index].JobID == jobID && s.attempts[index].AttemptNo == attemptNo {
			s.attempts[index].Compensated = true
			return
		}
	}
}

func (s *Service) refreshPersistedKeyRuntime() {
	database := persistence.DB()
	if database == nil || len(s.keys) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	type persistedRuntime struct {
		inflight       int
		successCount   int
		failureCount   int
		rateLimitCount int
		timeoutCount   int
		totalLatencyMS int64
		completedCount int64
		cooldownUntil  sql.NullTime
		lastSelectedAt sql.NullTime
		lastError      sql.NullString
	}

	snapshots := make(map[string]persistedRuntime, len(s.keys))
	rows, err := database.QueryContext(ctx, `
		SELECT alias, inflight, success_count, failure_count, rate_limit_count, timeout_count,
		       total_latency_ms, completed_count, cooldown_until, last_selected_at, last_error
		FROM ai_gateway_key_runtime
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var (
				alias string
				item  persistedRuntime
			)
			if scanErr := rows.Scan(
				&alias,
				&item.inflight,
				&item.successCount,
				&item.failureCount,
				&item.rateLimitCount,
				&item.timeoutCount,
				&item.totalLatencyMS,
				&item.completedCount,
				&item.cooldownUntil,
				&item.lastSelectedAt,
				&item.lastError,
			); scanErr != nil {
				continue
			}
			snapshots[strings.TrimSpace(alias)] = item
		}
	}

	runningCounts := map[string]int{}
	attemptRows, err := database.QueryContext(ctx, `
		SELECT key_alias, COUNT(*)
		FROM generation_attempts
		WHERE attempt_no > 0
		  AND status = 'running'
		  AND finished_at IS NULL
		  AND COALESCE(NULLIF(key_alias, ''), '') <> ''
		GROUP BY key_alias
	`)
	if err == nil {
		defer attemptRows.Close()
		for attemptRows.Next() {
			var (
				alias string
				count int
			)
			if scanErr := attemptRows.Scan(&alias, &count); scanErr != nil {
				continue
			}
			runningCounts[strings.TrimSpace(alias)] = count
		}
	}
	now := time.Now()
	staleInflightThreshold := now.Add(-5 * time.Minute)
	for alias, item := range s.keys {
		snapshot, hasSnapshot := snapshots[alias]
		if hasSnapshot {
			item.inflight = snapshot.inflight
			item.successCount = snapshot.successCount
			item.failureCount = snapshot.failureCount
			item.rateLimitCount = snapshot.rateLimitCount
			item.timeoutCount = snapshot.timeoutCount
			item.totalLatencyMS = snapshot.totalLatencyMS
			item.completedCount = snapshot.completedCount
			if snapshot.cooldownUntil.Valid {
				item.cooldownUntil = snapshot.cooldownUntil.Time
			} else {
				item.cooldownUntil = time.Time{}
			}
			if snapshot.lastSelectedAt.Valid {
				item.lastSelectedAt = snapshot.lastSelectedAt.Time
			} else {
				item.lastSelectedAt = time.Time{}
			}
			item.lastError = strings.TrimSpace(snapshot.lastError.String)
		}
		reconciledInflight := item.inflight
		if count, ok := runningCounts[alias]; ok {
			reconciledInflight = count
		} else if hasSnapshot {
			if snapshot.inflight > 0 {
				recentSelection := snapshot.lastSelectedAt.Valid && snapshot.lastSelectedAt.Time.After(staleInflightThreshold)
				if !recentSelection {
					reconciledInflight = 0
				}
			}
		} else {
			reconciledInflight = 0
		}
		item.inflight = reconciledInflight
		if !hasSnapshot || snapshot.inflight != reconciledInflight {
			reconcileKeyInflight(item, reconciledInflight)
		}
	}
	}

func pickKey(items []*keyRuntime, now time.Time) *keyRuntime {
	if len(items) == 0 {
		return nil
	}
	sort.Slice(items, func(i, j int) bool {
		li, lj := items[i].cooldownUntil.After(now), items[j].cooldownUntil.After(now)
		if li != lj {
			return !li
		}
		si, sj := loadScore(items[i]), loadScore(items[j])
		if si == sj {
			return items[i].lastSelectedAt.Before(items[j].lastSelectedAt)
		}
		return si < sj
	})
	for _, item := range items {
		if item.cooldownUntil.After(now) {
			continue
		}
		if item.inflight < item.softConcurrencyLimit {
			return item
		}
	}
	return items[0]
}

func loadScore(item *keyRuntime) float64 {
	if item.softConcurrencyLimit <= 0 {
		return float64(item.inflight)
	}
	return float64(item.inflight) / float64(item.softConcurrencyLimit)
}

func averageLatency(item *keyRuntime) int64 {
	if item.completedCount <= 0 {
		return 0
	}
	return item.totalLatencyMS / item.completedCount
}

func resolveQueueTier(item jobpkg.Item) string {
	if item.QueueTier != "" {
		return item.QueueTier
	}
	if strings.Contains(strings.ToLower(item.Priority), "paid") {
		return "paid"
	}
	return "trial"
}

func normalizeJobStatus(status string) string {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		return "queued"
	}
	return status
}

func estimateCost(queueTier, modelTarget string) string {
	if queueTier == "paid" || strings.Contains(strings.ToLower(modelTarget), "pro") {
		return "high"
	}
	return "standard"
}

func estimateRefundPoints(item jobpkg.Item) int {
	if !item.UsePoints {
		return 0
	}
	if strings.EqualFold(item.JobType, "preview") {
		return 2
	}
	return 8
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func uniqueStrings(items []string) []string {
	result := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, strings.TrimSpace(item))
	}
	return result
}

func fallback(value, backup string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return backup
	}
	return value
}

func maxInt(value, backup int) int {
	if value <= 0 {
		return backup
	}
	return value
}

func (s *Service) Simulate(req SimulationRequest) SimulationResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	provider := normalizeProviderID(fallback(req.Provider, s.provider))
	queueTier := fallback(req.QueueTier, "paid")
	modelAlias := fallback(req.ModelAlias, "preview")
	fallbackModel := s.previewModel
	if strings.EqualFold(strings.TrimSpace(modelAlias), "hd") {
		fallbackModel = s.hdModel
	}
	modelName := ResolveModelName(s.modelCatalog, provider, modelAlias, fallbackModel)
	scenario := NormalizeScenario(req.Scenario)
	autoRetry := req.AutoRetry || scenario == ErrorCodeRateLimited || scenario == ErrorCodeTimeout || scenario == ErrorCodeUpstream5xx
	executor := NewMockProviderExecutor(provider)

	now := time.Now()
	jobID := now.UnixNano()
	jobNo := fmt.Sprintf("SIM%v", jobID)
	state := &jobRuntime{JobSnapshot: JobSnapshot{
		JobID:         jobID,
		JobNo:         jobNo,
		UserID:        0,
		QueueTier:     queueTier,
		ModelTarget:   modelName,
		Status:        "running",
		AttemptCount:  0,
		CreatedAt:     now,
		StartedAt:     now,
		EstimatedCost: estimateCost(queueTier, modelName),
	}}
	s.jobs[jobID] = state

	result := SimulationResult{
		JobID:       jobID,
		JobNo:       jobNo,
		Provider:    provider,
		QueueTier:   queueTier,
		ModelName:   modelName,
		Scenario:    scenario,
		AttemptKeys: []string{},
		Attempts:    []AttemptRecord{},
	}

	firstKey := s.selectKey(provider, queueTier, modelName)
	firstAttempt := s.startSyntheticAttempt(state, provider, firstKey, queueTier, modelName, now)
	firstRequest := BuildSimulationProviderRequest(jobID, jobNo, provider, firstKey, modelName, queueTier)
	firstExecution := executor.Execute(firstRequest, scenario)
	result.AttemptKeys = append(result.AttemptKeys, firstKey)
	result.Attempts = append(result.Attempts, firstAttempt)
	s.finishSyntheticAttempt(state, &result.Attempts[0], firstExecution.Status, firstExecution.Policy, syntheticFinishedAt(result.Attempts[0].StartedAt, firstExecution.LatencyMS))

	if firstExecution.Status == "succeeded" {
		result.FinalStatus = "succeeded"
		result.Message = firstExecution.Message
		return result
	}

	if firstExecution.Policy.Retryable && autoRetry {
		retryKey := s.selectKey(provider, queueTier, modelName)
		retryTime := result.Attempts[0].FinishedAt.Add(120 * time.Millisecond)
		secondAttempt := s.startSyntheticAttempt(state, provider, retryKey, queueTier, modelName, retryTime)
		retryRequest := BuildSimulationProviderRequest(jobID, jobNo, provider, retryKey, modelName, queueTier)
		retryExecution := executor.Execute(retryRequest, "success")
		result.AttemptKeys = append(result.AttemptKeys, retryKey)
		result.Attempts = append(result.Attempts, secondAttempt)
		s.finishSyntheticAttempt(state, &result.Attempts[1], retryExecution.Status, retryExecution.Policy, syntheticFinishedAt(result.Attempts[1].StartedAt, retryExecution.LatencyMS))
		result.FinalStatus = retryExecution.Status
		result.RetryCount = 1
		result.Message = firstExecution.Message + "; retried on another key and recovered"
		return result
	}

	result.FinalStatus = "failed"
	result.Message = firstExecution.Message
	state.Status = "failed"
	state.statusTerminal = true
	state.FinishedAt = result.Attempts[0].FinishedAt
	state.LastError = firstExecution.Message

	if req.UsePoints && firstExecution.Policy.RefundPoints {
		compensation := CompensationRecord{
			JobID:        jobID,
			JobNo:        jobNo,
			UserID:       0,
			RefundPoints: estimateSimulationRefundPoints(modelAlias),
			Reason:       "simulation refunded points after failed generation",
			CreatedAt:    state.FinishedAt,
		}
		s.compensations = append([]CompensationRecord{compensation}, s.compensations...)
		if len(s.compensations) > 40 {
			s.compensations = s.compensations[:40]
		}
		if len(result.Attempts) > 0 {
			result.Attempts[0].Compensated = true
		}
		result.Compensation = &compensation
	}
	return result
}

func (s *Service) startSyntheticAttempt(state *jobRuntime, provider, keyAlias, queueTier, modelName string, startedAt time.Time) AttemptRecord {
	state.AssignedKey = keyAlias
	state.AttemptCount++
	state.Status = "running"
	attempt := AttemptRecord{
		AttemptNo: state.AttemptCount,
		JobID:     state.JobID,
		JobNo:     state.JobNo,
		UserID:    state.UserID,
		Provider:  provider,
		KeyAlias:  keyAlias,
		QueueTier: queueTier,
		ModelName: modelName,
		Status:    "running",
		StartedAt: startedAt,
	}
	s.attempts = append([]AttemptRecord{attempt}, s.attempts...)
	if len(s.attempts) > 40 {
		s.attempts = s.attempts[:40]
	}
	return attempt
}
func (s *Service) finishSyntheticAttempt(state *jobRuntime, attempt *AttemptRecord, status string, policy FailurePolicy, finishedAt time.Time) {
	attempt.Status = status
	attempt.ErrorCode = policy.Code
	if status == "failed" {
		attempt.ErrorMessage = failureMessageByScenario(policy.Code)
		attempt.Retryable = policy.Retryable
	} else {
		attempt.ErrorMessage = ""
		attempt.Retryable = false
	}
	attempt.FinishedAt = finishedAt
	for index := range s.attempts {
		if s.attempts[index].JobID == attempt.JobID && s.attempts[index].AttemptNo == attempt.AttemptNo {
			s.attempts[index] = *attempt
			break
		}
	}
	if status == "succeeded" {
		state.Status = "succeeded"
		state.FinishedAt = finishedAt
		state.statusTerminal = true
		state.LastError = ""
	}
}

func syntheticFinishedAt(startedAt time.Time, latencyMS int64) time.Time {
	if latencyMS <= 0 {
		latencyMS = 1
	}
	return startedAt.Add(time.Duration(latencyMS) * time.Millisecond)
}

func estimateSimulationRefundPoints(modelAlias string) int {
	if strings.EqualFold(strings.TrimSpace(modelAlias), "hd") {
		return 8
	}
	return 2
}

func loadPersistedKeyRuntime(item *keyRuntime) {
	database := persistence.DB()
	if database == nil || item == nil || strings.TrimSpace(item.alias) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cooldownUntil sql.NullTime
	var lastSelectedAt sql.NullTime
	var lastError sql.NullString
	_ = database.QueryRowContext(ctx, `
		SELECT inflight, success_count, failure_count, rate_limit_count, timeout_count,
		       total_latency_ms, completed_count, cooldown_until, last_selected_at, last_error
		FROM ai_gateway_key_runtime
		WHERE alias = $1
	`, item.alias).Scan(
		&item.inflight,
		&item.successCount,
		&item.failureCount,
		&item.rateLimitCount,
		&item.timeoutCount,
		&item.totalLatencyMS,
		&item.completedCount,
		&cooldownUntil,
		&lastSelectedAt,
		&lastError,
	)
	if cooldownUntil.Valid {
		item.cooldownUntil = cooldownUntil.Time
	}
	if lastSelectedAt.Valid {
		item.lastSelectedAt = lastSelectedAt.Time
	}
	if lastError.Valid {
		item.lastError = strings.TrimSpace(lastError.String)
	}
}
func ensureKeyRuntimeRecord(item *keyRuntime) {
	database := persistence.DB()
	if database == nil || item == nil || strings.TrimSpace(item.alias) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = database.ExecContext(ctx, `
		INSERT INTO ai_gateway_key_runtime (
			alias, provider, key_group, inflight, success_count, failure_count,
			rate_limit_count, timeout_count, total_latency_ms, completed_count,
			cooldown_until, last_selected_at, last_error, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13, NOW()
		)
		ON CONFLICT (alias) DO UPDATE SET
			provider = EXCLUDED.provider,
			key_group = EXCLUDED.key_group,
			updated_at = NOW()
	`, item.alias, item.provider, item.group, item.inflight, item.successCount, item.failureCount, item.rateLimitCount, item.timeoutCount, item.totalLatencyMS, item.completedCount, nullableTime(item.cooldownUntil), nullableTime(item.lastSelectedAt), item.lastError)
}

func markKeySelected(item *keyRuntime, selectedAt time.Time) {
	database := persistence.DB()
	if database == nil || item == nil || strings.TrimSpace(item.alias) == "" {
		return
	}
	ensureKeyRuntimeRecord(item)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = database.ExecContext(ctx, `
		UPDATE ai_gateway_key_runtime
		SET provider = $2,
		    key_group = $3,
		    inflight = GREATEST(inflight + 1, 0),
		    last_selected_at = $4,
		    updated_at = NOW()
		WHERE alias = $1
	`, item.alias, item.provider, item.group, selectedAt)
}

func reconcileKeyInflight(item *keyRuntime, inflight int) {
	database := persistence.DB()
	if database == nil || item == nil || strings.TrimSpace(item.alias) == "" {
		return
	}
	ensureKeyRuntimeRecord(item)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = database.ExecContext(ctx, `
		UPDATE ai_gateway_key_runtime
		SET provider = $2,
		    key_group = $3,
		    inflight = GREATEST($4, 0),
		    updated_at = NOW()
		WHERE alias = $1
	`, item.alias, item.provider, item.group, inflight)
}

func persistKeyCompletion(item *keyRuntime, succeeded bool, errorCode, errorMessage string, cooldownUntil time.Time, latencyMS int64) {
	database := persistence.DB()
	if database == nil || item == nil || strings.TrimSpace(item.alias) == "" {
		return
	}
	ensureKeyRuntimeRecord(item)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = database.ExecContext(ctx, `
		UPDATE ai_gateway_key_runtime
		SET provider = $2,
		    key_group = $3,
		    inflight = GREATEST(inflight - 1, 0),
		    success_count = success_count + $4,
		    failure_count = failure_count + $5,
		    rate_limit_count = rate_limit_count + $6,
		    timeout_count = timeout_count + $7,
		    total_latency_ms = total_latency_ms + $8,
		    completed_count = completed_count + 1,
		    cooldown_until = COALESCE($9, cooldown_until),
		    last_error = $10,
		    updated_at = NOW()
		WHERE alias = $1
	`, item.alias, item.provider, item.group,
		boolToInt(succeeded),
		boolToInt(!succeeded),
		boolToInt(!succeeded && strings.EqualFold(strings.TrimSpace(errorCode), ErrorCodeRateLimited)),
		boolToInt(!succeeded && strings.EqualFold(strings.TrimSpace(errorCode), ErrorCodeTimeout)),
		maxInt64(latencyMS, 0),
		nullableTime(cooldownUntil),
		strings.TrimSpace(errorMessage))
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func maxInt64(value, min int64) int64 {
	if value < min {
		return min
	}
	return value
}

func nullableTime(value time.Time) sql.NullTime {
	if value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}

func persistCompensation(item CompensationRecord, attemptNo int) {
	database := persistence.DB()
	if database == nil || item.JobID <= 0 || attemptNo <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = database.ExecContext(ctx, `
		INSERT INTO generation_compensations (job_id, attempt_no, user_id, job_no, refund_points, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, item.JobID, attemptNo, item.UserID, item.JobNo, item.RefundPoints, item.Reason, item.CreatedAt)
}

func listPersistedCompensations(userID int64, limit int) []CompensationRecord {
	database := persistence.DB()
	if database == nil {
		return []CompensationRecord{}
	}
	if limit <= 0 {
		limit = 12
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT job_id, job_no, user_id, refund_points, reason, created_at
		FROM generation_compensations
		WHERE ($1 = 0 OR user_id = $1)
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return []CompensationRecord{}
	}
	defer rows.Close()
	items := make([]CompensationRecord, 0)
	for rows.Next() {
		var item CompensationRecord
		if err := rows.Scan(&item.JobID, &item.JobNo, &item.UserID, &item.RefundPoints, &item.Reason, &item.CreatedAt); err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (s *Service) String() string {
	overview := s.BuildOverview(0)
	return fmt.Sprintf("provider=%s keys=%d running=%d", overview.Scheduler.Provider, overview.Scheduler.TotalKeys, overview.Scheduler.RunningJobs)
}
