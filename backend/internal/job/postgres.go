package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"nuoying-ai/backend/internal/persistence"
)

type jobPayload struct {
	GroomAssetIDs         []int64       `json:"groom_asset_ids"`
	BrideAssetIDs         []int64       `json:"bride_asset_ids"`
	SelectedResultAssetID int64         `json:"selected_result_asset_id,omitempty"`
	RefinementLevel       string        `json:"refinement_level,omitempty"`
	UsePackageEntitlement bool          `json:"use_package_entitlement"`
	UsePoints             bool          `json:"use_points"`
	AttemptCount          int           `json:"attempt_count,omitempty"`
	MaxAttempts           int           `json:"max_attempts,omitempty"`
	ErrorCode             string        `json:"error_code,omitempty"`
	ErrorMessage          string        `json:"error_message,omitempty"`
	NextRetryAt           string        `json:"next_retry_at,omitempty"`
	QueueTier             string        `json:"queue_tier,omitempty"`
	CurrentKeyAlias       string        `json:"current_key_alias,omitempty"`
	ExecutionMode         string        `json:"execution_mode,omitempty"`
	ExternalManaged       bool          `json:"external_managed,omitempty"`
	Progress              int           `json:"progress,omitempty"`
	Stage                 string        `json:"stage,omitempty"`
	StageText             string        `json:"stage_text,omitempty"`
	PreviewItems          []PreviewItem `json:"preview_items,omitempty"`
}

func createForUserInDB(userID int64, req CreateRequest) (Item, error) {
	database := persistence.DB()
	if database == nil {
		return Item{}, fmt.Errorf("database unavailable")
	}
	if err := persistence.EnsureUser(userID); err != nil {
		return Item{}, err
	}
	now := time.Now()
	item := Item{
		UserID:                userID,
		JobNo:                 fmt.Sprintf("JOB%v", now.UnixNano()),
		TemplateID:            req.TemplateID,
		GroomAssetIDs:         append([]int64{}, req.GroomAssetIDs...),
		BrideAssetIDs:         append([]int64{}, req.BrideAssetIDs...),
		SelectedResultAssetID: req.SelectedResultAssetID,
		RefinementLevel:       strings.TrimSpace(req.RefinementLevel),
		JobType:               strings.TrimSpace(req.JobType),
		UsePackageEntitlement: req.UsePackageEntitlement,
		UsePoints:             req.UsePoints,
		Priority:              resolvePriority(req),
		Status:                "queued",
		AttemptCount:          0,
		MaxAttempts:           3,
		Progress:              8,
		Stage:                 "queued",
		StageText:             "任务已进入队列，等待开始处理素材。",
		ResultAssetIDs:        []int64{},
		PreviewItems:          []PreviewItem{},
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if item.JobType == "" {
		item.JobType = "preview"
	}
	payload := buildPayload(item)
	assetIDs := append([]int64{}, item.GroomAssetIDs...)
	assetIDs = append(assetIDs, item.BrideAssetIDs...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		INSERT INTO generation_jobs (
			job_no, user_id, template_id, job_type, priority, status, model_target,
			input_asset_ids, result_asset_ids, queued_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8::jsonb, $9::jsonb, $10, $11, $12
		)
		RETURNING id
	`, item.JobNo, item.UserID, item.TemplateID, item.JobType, item.Priority, item.Status, item.ModelTarget, persistence.EncodeJSON(assetIDs), persistence.EncodeJSON(item.ResultAssetIDs), now, now, now)
	if err := row.Scan(&item.ID); err != nil {
		return Item{}, err
	}
	_, err := database.ExecContext(ctx, `
		INSERT INTO generation_attempts (job_id, attempt_no, provider, model_name, request_payload, response_payload, status, created_at)
		VALUES ($1, 0, '', '', $2::jsonb, '{}'::jsonb, 'queued', $3)
	`, item.ID, persistence.EncodeJSON(payload), now)
	if err != nil {
		return Item{}, err
	}
	recordJobEvent(item.ID, item.JobNo, item.UserID, 0, "job_created", "generation job created", map[string]any{
		"job_type":     item.JobType,
		"template_id":  item.TemplateID,
		"priority":     item.Priority,
		"selected_result_asset_id": item.SelectedResultAssetID,
		"refinement_level": item.RefinementLevel,
		"execution_mode": item.ExecutionMode,
	})
	return item, nil
}

func getFromDB(id int64) (Item, bool) {
	database := persistence.DB()
	if database == nil || id <= 0 {
		return Item{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	row := database.QueryRowContext(ctx, `
		SELECT id, job_no, user_id, template_id, job_type, priority, status, model_target,
		       input_asset_ids, result_asset_ids, attempt_count, max_attempts, error_code, error_message, next_retry_at, started_at, finished_at, locked_at, worker_id, created_at, updated_at
		FROM generation_jobs WHERE id = $1
	`, id)
	item, err := scanJobRow(row.Scan)
	if err != nil {
		return Item{}, false
	}
	loadJobPayload(&item)
	return item, true
}

func listFromDBWithFilter(filter ListFilter) []Item {
	if !persistence.Enabled() {
		return nil
	}
	database := persistence.DB()
	if database == nil {
		return nil
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT id, job_no, user_id, template_id, job_type, priority, status, model_target,
		       input_asset_ids, result_asset_ids, attempt_count, max_attempts, error_code, error_message, next_retry_at, started_at, finished_at, locked_at, worker_id, created_at, updated_at
		FROM generation_jobs
		WHERE ($1 = 0 OR user_id = $1)
		  AND ($2 = '' OR status = $2)
		  AND ($3 = 0 OR id < $3)
		  AND ($4::timestamptz IS NULL OR created_at >= $4)
		  AND ($5::timestamptz IS NULL OR created_at <= $5)
		ORDER BY created_at DESC, id DESC
		LIMIT $6
	`, filter.UserID, strings.TrimSpace(filter.Status), filter.BeforeID, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		item, err := scanJobRow(rows.Scan)
		if err != nil {
			continue
		}
		loadJobPayload(&item)
		items = append(items, item)
	}
	return items
}

func listQueuedFromDB(limit int) []Item {
	if !persistence.Enabled() {
		return nil
	}
	if limit <= 0 {
		limit = 10
	}
	database := persistence.DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT id, job_no, user_id, template_id, job_type, priority, status, model_target,
		       input_asset_ids, result_asset_ids, attempt_count, max_attempts, error_code, error_message, next_retry_at, started_at, finished_at, locked_at, worker_id, created_at, updated_at
		FROM generation_jobs
		WHERE status = 'queued' AND (next_retry_at IS NULL OR next_retry_at <= NOW())
		ORDER BY created_at ASC, id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		item, err := scanJobRow(rows.Scan)
		if err != nil {
			continue
		}
		loadJobPayload(&item)
		items = append(items, item)
	}
	return items
}

func claimNextQueuedFromDB(workerID string) (Item, bool) {
	if !persistence.Enabled() {
		return Item{}, false
	}
	trimmedWorkerID := strings.TrimSpace(workerID)
	if trimmedWorkerID == "" {
		trimmedWorkerID = "worker-default"
	}
	database := persistence.DB()
	if database == nil {
		return Item{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, false
	}
	defer func() { _ = tx.Rollback() }()

	row := tx.QueryRowContext(ctx, `
		WITH candidate AS (
			SELECT id
			FROM generation_jobs
			WHERE status = 'queued'
			  AND (next_retry_at IS NULL OR next_retry_at <= NOW())
			  AND (locked_at IS NULL OR locked_at < NOW() - INTERVAL '5 minutes')
			ORDER BY created_at ASC, id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE generation_jobs j
		SET locked_at = NOW(),
		    worker_id = $1,
		    updated_at = NOW()
		FROM candidate
		WHERE j.id = candidate.id
		RETURNING j.id, j.job_no, j.user_id, j.template_id, j.job_type, j.priority, j.status, j.model_target,
		          j.input_asset_ids, j.result_asset_ids, j.attempt_count, j.max_attempts, j.error_code, j.error_message, j.next_retry_at, j.started_at, j.finished_at, j.locked_at, j.worker_id, j.created_at, j.updated_at
	`, trimmedWorkerID)
	item, err := scanJobRow(row.Scan)
	if err != nil {
		return Item{}, false
	}
	loadJobPayload(&item)
	if err := tx.Commit(); err != nil {
		return Item{}, false
	}
	recordJobEvent(item.ID, item.JobNo, item.UserID, item.AttemptCount, "job_claimed", "worker claimed queued job", map[string]any{
		"worker_id": trimmedWorkerID,
	})
	return item, true
}

func releaseClaimInDB(id int64) bool {
	if !persistence.Enabled() || id <= 0 {
		return false
	}
	database := persistence.DB()
	if database == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE generation_jobs
		SET locked_at = NULL,
		    worker_id = NULL,
		    updated_at = NOW()
		WHERE id = $1
	`, id)
	return err == nil
}

func heartbeatClaimInDB(id int64, workerID string) bool {
	if !persistence.Enabled() || id <= 0 {
		return false
	}
	trimmedWorkerID := strings.TrimSpace(workerID)
	if trimmedWorkerID == "" {
		return false
	}
	database := persistence.DB()
	if database == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := database.ExecContext(ctx, `
		UPDATE generation_jobs
		SET locked_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
		  AND worker_id = $2
		  AND status = 'running'
	`, id, trimmedWorkerID)
	if err != nil {
		return false
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false
	}
	if affected > 0 {
		recordJobEvent(id, "", 0, 0, "worker_heartbeat", "worker heartbeat refreshed claim", map[string]any{
			"worker_id": trimmedWorkerID,
		})
	}
	return affected > 0
}

func recoverStaleRunningInDB(timeout time.Duration) int {
	if !persistence.Enabled() {
		return 0
	}
	if timeout <= 0 {
		timeout = 15 * time.Minute
	}
	database := persistence.DB()
	if database == nil {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return 0
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT j.id, j.job_no, j.user_id, j.template_id, j.job_type, j.priority, j.status, j.model_target,
		       j.input_asset_ids, j.result_asset_ids, j.attempt_count, j.max_attempts, j.error_code, j.error_message, j.next_retry_at, j.started_at, j.finished_at, j.locked_at, j.worker_id, j.created_at, j.updated_at
		FROM generation_jobs j
		LEFT JOIN generation_attempts a
		  ON a.job_id = j.id
		 AND a.attempt_no = j.attempt_count
		 AND a.status = 'running'
		 AND a.finished_at IS NULL
		WHERE j.status = 'running'
		  AND (
			(j.started_at IS NOT NULL AND j.started_at < NOW() - ($1 * INTERVAL '1 second') AND a.id IS NULL)
			OR
			(a.started_at IS NOT NULL AND a.started_at < NOW() - ($1 * INTERVAL '1 second')
			 AND (j.locked_at IS NULL OR j.locked_at < NOW() - (($1 / 2) * INTERVAL '1 second')))
		  )
		FOR UPDATE OF j SKIP LOCKED
	`, int(timeout.Seconds()))
	if err != nil {
		return 0
	}
	defer rows.Close()

	type recoveredJob struct {
		item Item
	}
	recoveredItems := make([]recoveredJob, 0)
	for rows.Next() {
		item, scanErr := scanJobRow(rows.Scan)
		if scanErr != nil {
			continue
		}
		recoveredItems = append(recoveredItems, recoveredJob{item: item})
	}
	if err := rows.Err(); err != nil {
		return 0
	}
	rows.Close()
	if len(recoveredItems) == 0 {
		if err := tx.Commit(); err != nil {
			return 0
		}
		return 0
	}

	now := time.Now()
	recovered := 0
	for _, candidate := range recoveredItems {
		item := candidate.item
		var payloadRaw string
		if err := tx.QueryRowContext(ctx, `SELECT request_payload FROM generation_attempts WHERE job_id = $1 AND attempt_no = 0`, item.ID).Scan(&payloadRaw); err == nil {
			var payload jobPayload
			if decodeErr := persistence.DecodeJSON(payloadRaw, &payload); decodeErr == nil {
				item.GroomAssetIDs = append([]int64{}, payload.GroomAssetIDs...)
				item.BrideAssetIDs = append([]int64{}, payload.BrideAssetIDs...)
				item.UsePackageEntitlement = payload.UsePackageEntitlement
				item.UsePoints = payload.UsePoints
				item.AttemptCount = payload.AttemptCount
				item.MaxAttempts = payload.MaxAttempts
				item.ErrorCode = payload.ErrorCode
				item.ErrorMessage = payload.ErrorMessage
				item.NextRetryAt = persistence.ParseRFC3339Time(payload.NextRetryAt)
				item.QueueTier = payload.QueueTier
				item.CurrentKeyAlias = payload.CurrentKeyAlias
				item.ExecutionMode = payload.ExecutionMode
				item.ExternalManaged = payload.ExternalManaged
				item.Progress = payload.Progress
				item.Stage = payload.Stage
				item.StageText = payload.StageText
				item.PreviewItems = append([]PreviewItem{}, payload.PreviewItems...)
			}
		}
		item.Status = "queued"
		item.Stage = "queued"
		item.Progress = 8
		item.ErrorCode = "worker_recovered"
		item.ErrorMessage = "worker execution stalled and has been re-queued"
		item.StageText = "任务执行超时，系统已自动重新入队。"
		item.NextRetryAt = now
		item.StartedAt = time.Time{}
		item.FinishedAt = time.Time{}
		item.UpdatedAt = now

		if _, err := tx.ExecContext(ctx, `
			UPDATE generation_attempts
			SET request_payload = $2::jsonb,
			    response_payload = $3::jsonb,
			    status = $4,
			    finished_at = CASE WHEN $4 IN ('succeeded', 'failed') THEN NOW() ELSE finished_at END
			WHERE job_id = $1 AND attempt_no = 0
		`, item.ID, persistence.EncodeJSON(buildPayload(item)), persistence.EncodeJSON(map[string]any{"preview_items": item.PreviewItems}), item.Status); err != nil {
			return 0
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE generation_jobs
			SET status = $2,
			    model_target = $3,
			    result_asset_ids = $4::jsonb,
			    updated_at = $5,
			    attempt_count = $6,
			    max_attempts = $7,
			    error_code = $8,
			    error_message = $9,
			    next_retry_at = $10,
			    started_at = NULL,
			    finished_at = NULL,
			    locked_at = NULL,
			    worker_id = NULL
			WHERE id = $1
		`, item.ID, item.Status, item.ModelTarget, persistence.EncodeJSON(item.ResultAssetIDs), item.UpdatedAt, item.AttemptCount, item.MaxAttempts, item.ErrorCode, item.ErrorMessage, nullableTime(item.NextRetryAt)); err != nil {
			return 0
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE generation_attempts
			SET status = 'failed',
			    provider_error_code = 'worker_recovered',
			    provider_error_message = 'worker execution stalled and has been re-queued',
			    finished_at = COALESCE(finished_at, NOW())
			WHERE job_id = $1
			  AND attempt_no = $2
			  AND status = 'running'
			  AND finished_at IS NULL
		`, item.ID, item.AttemptCount); err != nil {
			return 0
		}
		recovered++
		recordJobEvent(item.ID, item.JobNo, item.UserID, item.AttemptCount, "job_recovered", "stale running job re-queued by worker recovery", map[string]any{
			"worker_id":  item.WorkerID,
			"error_code": item.ErrorCode,
		})
	}
	if err := tx.Commit(); err != nil {
		return 0
	}
	return recovered
}

func setDispatchMetaInDB(id int64, queueTier, modelTarget, keyAlias string) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.QueueTier = queueTier
	item.ModelTarget = modelTarget
	item.CurrentKeyAlias = keyAlias
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) {
		return Item{}, false
	}
	if !updateJobColumns(item) {
		return Item{}, false
	}
	return item, true
}

func setExecutionMetaInDB(id int64, executionMode string, externalManaged bool) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.ExecutionMode = executionMode
	item.ExternalManaged = externalManaged
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) {
		return Item{}, false
	}
	if !updateJobColumns(item) {
		return Item{}, false
	}
	return item, true
}

func updateRuntimeStatusInDB(id int64, status, stage, stageText string, progress int) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	if strings.TrimSpace(status) != "" {
		item.Status = strings.TrimSpace(status)
	}
	if strings.TrimSpace(stage) != "" {
		item.Stage = strings.TrimSpace(stage)
	}
	if strings.TrimSpace(stageText) != "" {
		item.StageText = strings.TrimSpace(stageText)
	}
	if progress >= 0 {
		item.Progress = progress
	}
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) || !updateJobColumns(item) {
		return Item{}, false
	}
	return item, true
}

func completeWithPreviewItemsInDB(id int64, previewItems []PreviewItem, resultAssetIDs []int64, stageText string) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.Status = "succeeded"
	item.Progress = 100
	item.Stage = "completed"
	if strings.TrimSpace(stageText) != "" {
		item.StageText = strings.TrimSpace(stageText)
	}
	item.PreviewItems = append([]PreviewItem{}, previewItems...)
	item.ResultAssetIDs = append([]int64{}, resultAssetIDs...)
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) || !updateJobColumns(item) {
		return Item{}, false
	}
	return item, true
}

func failInDB(id int64, stageText string) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.Status = "failed"
	item.Stage = "failed"
	item.Progress = 100
	if strings.TrimSpace(stageText) != "" {
		item.StageText = strings.TrimSpace(stageText)
	}
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) || !updateJobColumns(item) {
		return Item{}, false
	}
	return item, true
}

func buildPayload(item Item) jobPayload {
	return jobPayload{
		GroomAssetIDs:         append([]int64{}, item.GroomAssetIDs...),
		BrideAssetIDs:         append([]int64{}, item.BrideAssetIDs...),
		SelectedResultAssetID: item.SelectedResultAssetID,
		RefinementLevel:       item.RefinementLevel,
		UsePackageEntitlement: item.UsePackageEntitlement,
		UsePoints:             item.UsePoints,
		AttemptCount:          item.AttemptCount,
		MaxAttempts:           item.MaxAttempts,
		ErrorCode:             item.ErrorCode,
		ErrorMessage:          item.ErrorMessage,
		NextRetryAt:           persistence.FormatRFC3339Time(item.NextRetryAt),
		QueueTier:             item.QueueTier,
		CurrentKeyAlias:       item.CurrentKeyAlias,
		ExecutionMode:         item.ExecutionMode,
		ExternalManaged:       item.ExternalManaged,
		Progress:              item.Progress,
		Stage:                 item.Stage,
		StageText:             item.StageText,
		PreviewItems:          append([]PreviewItem{}, item.PreviewItems...),
	}
}

func saveJobPayload(item Item) bool {
	database := persistence.DB()
	if database == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE generation_attempts
		SET request_payload = $2::jsonb,
		    response_payload = $3::jsonb,
		    status = $4,
		    finished_at = CASE WHEN $4 IN ('succeeded', 'failed') THEN NOW() ELSE finished_at END
		WHERE job_id = $1 AND attempt_no = 0
	`, item.ID, persistence.EncodeJSON(buildPayload(item)), persistence.EncodeJSON(map[string]any{"preview_items": item.PreviewItems}), item.Status)
	return err == nil
}

func updateJobColumns(item Item) bool {
	database := persistence.DB()
	if database == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE generation_jobs
		SET status = $2,
		    model_target = $3,
		    result_asset_ids = $4::jsonb,
		    updated_at = $5,
		    attempt_count = $6,
		    max_attempts = $7,
		    error_code = $8,
		    error_message = $9,
		    next_retry_at = $10,
		    started_at = CASE
		        WHEN $2 = 'running' THEN COALESCE(started_at, NOW())
		        WHEN $2 = 'queued' THEN NULL
		        ELSE started_at
		    END,
		    finished_at = CASE
		        WHEN $2 IN ('succeeded', 'failed') AND $10 IS NULL THEN NOW()
		        WHEN $2 = 'queued' THEN NULL
		        ELSE finished_at
		    END
		WHERE id = $1
	`, item.ID, item.Status, item.ModelTarget, persistence.EncodeJSON(item.ResultAssetIDs), item.UpdatedAt, item.AttemptCount, item.MaxAttempts, item.ErrorCode, item.ErrorMessage, nullableTime(item.NextRetryAt))
	return err == nil
}

func loadJobPayload(item *Item) {
	database := persistence.DB()
	if database == nil || item == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var payloadRaw string
	_ = database.QueryRowContext(ctx, `SELECT request_payload FROM generation_attempts WHERE job_id = $1 AND attempt_no = 0`, item.ID).Scan(&payloadRaw)
	var payload jobPayload
	_ = persistence.DecodeJSON(payloadRaw, &payload)
	item.GroomAssetIDs = append([]int64{}, payload.GroomAssetIDs...)
	item.BrideAssetIDs = append([]int64{}, payload.BrideAssetIDs...)
	item.SelectedResultAssetID = payload.SelectedResultAssetID
	item.RefinementLevel = payload.RefinementLevel
	item.UsePackageEntitlement = payload.UsePackageEntitlement
	item.UsePoints = payload.UsePoints
	item.AttemptCount = payload.AttemptCount
	item.MaxAttempts = payload.MaxAttempts
	item.ErrorCode = payload.ErrorCode
	item.ErrorMessage = payload.ErrorMessage
	item.NextRetryAt = persistence.ParseRFC3339Time(payload.NextRetryAt)
	item.QueueTier = payload.QueueTier
	item.CurrentKeyAlias = payload.CurrentKeyAlias
	item.ExecutionMode = payload.ExecutionMode
	item.ExternalManaged = payload.ExternalManaged
	item.Progress = payload.Progress
	item.Stage = payload.Stage
	item.StageText = payload.StageText
	item.PreviewItems = append([]PreviewItem{}, payload.PreviewItems...)
	if item.Progress == 0 {
		item.Progress = 8
	}
	if item.MaxAttempts <= 0 {
		item.MaxAttempts = 3
	}
	if item.Stage == "" {
		item.Stage = "queued"
	}
	if item.StageText == "" {
		item.StageText = "任务已进入队列，等待开始处理素材。"
	}
}

func scanJobRow(scan func(dest ...any) error) (Item, error) {
	var (
		item       Item
		status     string
		inputRaw   string
		resultRaw  string
		nextRetryAt sql.NullTime
		startedAt   sql.NullTime
		finishedAt  sql.NullTime
		lockedAt    sql.NullTime
		workerID    sql.NullString
	)
	if err := scan(&item.ID, &item.JobNo, &item.UserID, &item.TemplateID, &item.JobType, &item.Priority, &status, &item.ModelTarget, &inputRaw, &resultRaw, &item.AttemptCount, &item.MaxAttempts, &item.ErrorCode, &item.ErrorMessage, &nextRetryAt, &startedAt, &finishedAt, &lockedAt, &workerID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return Item{}, err
	}
	item.Status = strings.TrimSpace(status)
	if nextRetryAt.Valid {
		item.NextRetryAt = nextRetryAt.Time
	}
	if startedAt.Valid {
		item.StartedAt = startedAt.Time
	}
	if finishedAt.Valid {
		item.FinishedAt = finishedAt.Time
	}
	if lockedAt.Valid {
		item.LockedAt = lockedAt.Time
	}
	item.WorkerID = strings.TrimSpace(workerID.String)
	_ = persistence.DecodeJSON(inputRaw, &[]int64{})
	_ = persistence.DecodeJSON(resultRaw, &item.ResultAssetIDs)
	return item, nil
}

func markAttemptStartedInDB(id int64) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.AttemptCount++
	item.ErrorCode = ""
	item.ErrorMessage = ""
	item.NextRetryAt = time.Time{}
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) || !updateJobColumns(item) {
		return Item{}, false
	}
	createGenerationAttemptRecord(item)
	recordJobEvent(item.ID, item.JobNo, item.UserID, item.AttemptCount, "attempt_started", "generation attempt started", map[string]any{
		"attempt_no":  item.AttemptCount,
		"queue_tier":  item.QueueTier,
		"model_target": item.ModelTarget,
		"key_alias":   item.CurrentKeyAlias,
	})
	return item, true
}

func scheduleRetryInDB(id int64, errorCode, errorMessage string, backoff time.Duration) (Item, bool) {
	item, ok := getFromDB(id)
	if !ok {
		return Item{}, false
	}
	item.Status = "queued"
	item.Stage = "queued"
	item.Progress = 8
	item.ErrorCode = strings.TrimSpace(errorCode)
	item.ErrorMessage = strings.TrimSpace(errorMessage)
	item.StageText = "任务将在稍后自动重试。"
	item.NextRetryAt = time.Now().Add(backoff)
	item.StartedAt = time.Time{}
	item.FinishedAt = time.Time{}
	item.UpdatedAt = time.Now()
	if !saveJobPayload(item) || !updateJobColumns(item) {
		return Item{}, false
	}
	recordJobEvent(item.ID, item.JobNo, item.UserID, item.AttemptCount, "job_retried", "generation job scheduled for retry", map[string]any{
		"error_code":    item.ErrorCode,
		"error_message": item.ErrorMessage,
		"backoff_ms":    backoff.Milliseconds(),
		"next_retry_at": persistence.FormatRFC3339Time(item.NextRetryAt),
	})
	return item, true
}

func nullableTime(value time.Time) sql.NullTime {
	if value.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value, Valid: true}
}

func createGenerationAttemptRecord(item Item) bool {
	database := persistence.DB()
	if database == nil || item.ID <= 0 || item.AttemptCount <= 0 {
		return false
	}
	startedAt := item.UpdatedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		INSERT INTO generation_attempts (
			job_id, attempt_no, provider, key_alias, queue_tier, model_name,
			request_payload, response_payload, status, started_at, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7::jsonb, $8::jsonb, 'running', $9, $10
		)
		ON CONFLICT (job_id, attempt_no) DO UPDATE SET
			provider = EXCLUDED.provider,
			key_alias = EXCLUDED.key_alias,
			queue_tier = EXCLUDED.queue_tier,
			model_name = EXCLUDED.model_name,
			request_payload = EXCLUDED.request_payload,
			response_payload = EXCLUDED.response_payload,
			status = EXCLUDED.status,
			started_at = EXCLUDED.started_at
	`, item.ID, item.AttemptCount, providerAliasFromKey(item.CurrentKeyAlias), item.CurrentKeyAlias, item.QueueTier, item.ModelTarget, persistence.EncodeJSON(buildPayload(item)), persistence.EncodeJSON(map[string]any{"job_status": item.Status}), startedAt, startedAt)
	return err == nil
}

func finishGenerationAttemptRecord(item Item, finish AttemptFinish) bool {
	database := persistence.DB()
	if database == nil || item.ID <= 0 || item.AttemptCount <= 0 {
		return false
	}
	status := strings.TrimSpace(finish.Status)
	if status == "" {
		status = strings.TrimSpace(item.Status)
	}
	errorCode := strings.TrimSpace(finish.ErrorCode)
	if errorCode == "" {
		errorCode = strings.TrimSpace(item.ErrorCode)
	}
	errorMessage := strings.TrimSpace(finish.ErrorMessage)
	if errorMessage == "" {
		errorMessage = strings.TrimSpace(item.ErrorMessage)
	}
	finishedAt := item.UpdatedAt
	if finishedAt.IsZero() {
		finishedAt = time.Now()
	}
	responsePayload := map[string]any{
		"job_status":        item.Status,
		"preview_items":     item.PreviewItems,
		"response_excerpt":  strings.TrimSpace(finish.ResponseExcerpt),
		"output_text":       strings.TrimSpace(finish.OutputText),
		"image_urls":        append([]string{}, finish.ImageURLs...),
		"provider_message":  errorMessage,
		"job_error_message": item.ErrorMessage,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := database.ExecContext(ctx, `
		UPDATE generation_attempts
		SET status = $3,
		    provider_error_code = $4,
		    provider_error_message = $5,
		    response_payload = $6::jsonb,
		    http_status = $7,
		    latency_ms = $8,
		    finished_at = $9
		WHERE job_id = $1 AND attempt_no = $2
	`, item.ID, item.AttemptCount, status, errorCode, errorMessage, persistence.EncodeJSON(responsePayload), finish.HTTPStatus, finish.LatencyMS, finishedAt)
	if err == nil {
		recordJobEvent(item.ID, item.JobNo, item.UserID, item.AttemptCount, "attempt_finished", "generation attempt finished", map[string]any{
			"status":       status,
			"http_status":  finish.HTTPStatus,
			"latency_ms":   finish.LatencyMS,
			"error_code":   errorCode,
			"error_message": errorMessage,
		})
	}
	return err == nil
}

func recordJobEvent(jobID int64, jobNo string, userID int64, attemptNo int, eventType, summary string, payload map[string]any) bool {
	database := persistence.DB()
	if database == nil || jobID <= 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if strings.TrimSpace(jobNo) == "" || userID <= 0 {
		_ = database.QueryRowContext(ctx, `SELECT job_no, user_id FROM generation_jobs WHERE id = $1`, jobID).Scan(&jobNo, &userID)
	}
	_, err := database.ExecContext(ctx, `
		INSERT INTO generation_job_events (job_id, attempt_no, event_type, summary, payload, created_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, NOW())
	`, jobID, attemptNo, strings.TrimSpace(eventType), strings.TrimSpace(summary), persistence.EncodeJSON(payload))
	return err == nil
}

func listEventsFromDB(jobID int64) []Event {
	database := persistence.DB()
	if database == nil || jobID <= 0 {
		return []Event{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT e.id, e.job_id, j.job_no, j.user_id, e.attempt_no, e.event_type, e.summary, e.payload, e.created_at
		FROM generation_job_events e
		JOIN generation_jobs j ON j.id = e.job_id
		WHERE e.job_id = $1
		ORDER BY e.created_at DESC, e.id DESC
	`, jobID)
	if err != nil {
		return []Event{}
	}
	defer rows.Close()
	items := make([]Event, 0)
	for rows.Next() {
		item, ok := scanEventRow(rows.Scan)
		if !ok {
			continue
		}
		items = append(items, item)
	}
	return items
}

func searchEventsFromDB(filter EventFilter) []Event {
	database := persistence.DB()
	if database == nil {
		return []Event{}
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT e.id, e.job_id, j.job_no, j.user_id, e.attempt_no, e.event_type, e.summary, e.payload, e.created_at
		FROM generation_job_events e
		JOIN generation_jobs j ON j.id = e.job_id
		WHERE ($1 = 0 OR j.user_id = $1)
		  AND ($2 = 0 OR e.job_id = $2)
		  AND ($3 = '' OR e.event_type = $3)
		  AND ($4 = 0 OR e.id < $4)
		  AND ($5::timestamptz IS NULL OR e.created_at >= $5)
		  AND ($6::timestamptz IS NULL OR e.created_at <= $6)
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT $7
	`, filter.UserID, filter.JobID, strings.TrimSpace(filter.EventType), filter.BeforeID, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), limit)
	if err != nil {
		return []Event{}
	}
	defer rows.Close()
	items := make([]Event, 0)
	for rows.Next() {
		item, ok := scanEventRow(rows.Scan)
		if !ok {
			continue
		}
		items = append(items, item)
	}
	return items
}

func scanEventRow(scan func(dest ...any) error) (Event, bool) {
	var (
		item      Event
		payloadRaw []byte
	)
	if err := scan(&item.ID, &item.JobID, &item.JobNo, &item.UserID, &item.AttemptNo, &item.EventType, &item.Summary, &payloadRaw, &item.CreatedAt); err != nil {
		return Event{}, false
	}
	item.Payload = normalizeJSONRaw(payloadRaw)
	return item, true
}

func providerAliasFromKey(currentKeyAlias string) string {
	parts := strings.Split(strings.TrimSpace(currentKeyAlias), ":")
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}

func listAttemptsFromDB(jobID int64) []Attempt {
	database := persistence.DB()
	if database == nil || jobID <= 0 {
		return []Attempt{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT a.id, a.job_id, j.job_no, j.user_id, a.attempt_no, a.provider, a.key_alias, a.queue_tier, a.model_name,
		       status, http_status, provider_error_code, provider_error_message, latency_ms,
		       request_payload, response_payload, started_at, finished_at, a.created_at
		FROM generation_attempts a
		JOIN generation_jobs j ON j.id = a.job_id
		WHERE a.job_id = $1 AND a.attempt_no > 0
		ORDER BY attempt_no ASC, id ASC
	`, jobID)
	if err != nil {
		return []Attempt{}
	}
	defer rows.Close()

	items := make([]Attempt, 0)
	for rows.Next() {
		item, ok := scanAttemptRow(rows.Scan)
		if !ok {
			continue
		}
		items = append(items, item)
	}
	return items
}

func searchAttemptsFromDB(filter AttemptFilter) []Attempt {
	database := persistence.DB()
	if database == nil {
		return []Attempt{}
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := database.QueryContext(ctx, `
		SELECT a.id, a.job_id, j.job_no, j.user_id, a.attempt_no, a.provider, a.key_alias, a.queue_tier, a.model_name,
		       status, http_status, provider_error_code, provider_error_message, latency_ms,
		       request_payload, response_payload, started_at, finished_at, a.created_at
		FROM generation_attempts a
		JOIN generation_jobs j ON j.id = a.job_id
		WHERE a.attempt_no > 0
		  AND ($1 = 0 OR j.user_id = $1)
		  AND ($2 = 0 OR a.job_id = $2)
		  AND ($3 = '' OR a.status = $3)
		  AND ($4 = '' OR a.provider = $4)
		  AND ($5 = '' OR a.key_alias = $5)
		  AND ($6 = '' OR a.provider_error_code = $6)
		  AND ($7 = 0 OR a.id < $7)
		  AND ($8::timestamptz IS NULL OR a.created_at >= $8)
		  AND ($9::timestamptz IS NULL OR a.created_at <= $9)
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $10
	`, filter.UserID, filter.JobID, strings.TrimSpace(filter.Status), strings.TrimSpace(filter.Provider), strings.TrimSpace(filter.KeyAlias), strings.TrimSpace(filter.ProviderErrorCode), filter.BeforeID, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), limit)
	if err != nil {
		return []Attempt{}
	}
	defer rows.Close()

	items := make([]Attempt, 0)
	for rows.Next() {
		item, ok := scanAttemptRow(rows.Scan)
		if !ok {
			continue
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func scanAttemptRow(scan func(dest ...any) error) (Attempt, bool) {
	var (
		item                 Attempt
		keyAlias             sql.NullString
		queueTier            sql.NullString
		httpStatus           sql.NullInt64
		providerErrorCode    sql.NullString
		providerErrorMessage sql.NullString
		latencyMS            sql.NullInt64
		requestRaw           []byte
		responseRaw          []byte
		startedAt            sql.NullTime
		finishedAt           sql.NullTime
	)
	if err := scan(
		&item.ID,
		&item.JobID,
		&item.JobNo,
		&item.UserID,
		&item.AttemptNo,
		&item.Provider,
		&keyAlias,
		&queueTier,
		&item.ModelName,
		&item.Status,
		&httpStatus,
		&providerErrorCode,
		&providerErrorMessage,
		&latencyMS,
		&requestRaw,
		&responseRaw,
		&startedAt,
		&finishedAt,
		&item.CreatedAt,
	); err != nil {
		return Attempt{}, false
	}
	item.KeyAlias = strings.TrimSpace(keyAlias.String)
	item.QueueTier = strings.TrimSpace(queueTier.String)
	if httpStatus.Valid {
		item.HTTPStatus = int(httpStatus.Int64)
	}
	item.ProviderErrorCode = strings.TrimSpace(providerErrorCode.String)
	item.ProviderErrorMessage = strings.TrimSpace(providerErrorMessage.String)
	if latencyMS.Valid {
		item.LatencyMS = latencyMS.Int64
	}
	item.RequestPayload = normalizeJSONRaw(requestRaw)
	item.ResponsePayload = normalizeJSONRaw(responseRaw)
	if startedAt.Valid {
		item.StartedAt = startedAt.Time
	}
	if finishedAt.Valid {
		item.FinishedAt = finishedAt.Time
	}
	item.Recovered = strings.EqualFold(item.ProviderErrorCode, "worker_recovered")
	item.Compensated = isAttemptCompensated(item.JobID, item.AttemptNo)
	return item, true
}

func isAttemptCompensated(jobID int64, attemptNo int) bool {
	database := persistence.DB()
	if database == nil || jobID <= 0 || attemptNo <= 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var exists bool
	_ = database.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM generation_compensations
			WHERE job_id = $1 AND attempt_no = $2
		)
	`, jobID, attemptNo).Scan(&exists)
	return exists
}

func normalizeJSONRaw(raw []byte) json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return json.RawMessage("{}")
	}
	return json.RawMessage(trimmed)
}

func getStatsFromDB(filter StatsFilter) Stats {
	database := persistence.DB()
	if database == nil {
		return Stats{}
	}
	groupLimit := filter.GroupLimit
	if groupLimit <= 0 {
		groupLimit = 10
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var stats Stats
	_ = database.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS job_total,
			COUNT(*) FILTER (WHERE status = 'queued') AS job_queued,
			COUNT(*) FILTER (WHERE status = 'running') AS job_running,
			COUNT(*) FILTER (WHERE status = 'succeeded') AS job_succeeded,
			COUNT(*) FILTER (WHERE status = 'failed') AS job_failed,
			COUNT(*) FILTER (WHERE attempt_count > 1) AS job_retried
		FROM generation_jobs
		WHERE ($1 = 0 OR user_id = $1)
		  AND ($2::timestamptz IS NULL OR created_at >= $2)
		  AND ($3::timestamptz IS NULL OR created_at <= $3)
	`, filter.UserID, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo)).Scan(
		&stats.JobTotal,
		&stats.JobQueued,
		&stats.JobRunning,
		&stats.JobSucceeded,
		&stats.JobFailed,
		&stats.JobRetried,
	)

	var avgLatency sql.NullFloat64
	_ = database.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS attempt_total,
			COUNT(DISTINCT job_id) FILTER (WHERE provider_error_code = 'worker_recovered') AS job_recovered,
			COUNT(*) FILTER (WHERE status = 'running' AND finished_at IS NULL) AS attempt_running,
			COUNT(*) FILTER (WHERE status = 'succeeded') AS attempt_succeeded,
			COUNT(*) FILTER (WHERE status = 'failed') AS attempt_failed,
			COUNT(*) FILTER (WHERE provider_error_code = 'worker_recovered') AS attempt_recovered,
			COUNT(*) FILTER (WHERE provider_error_code = 'rate_limited') AS attempt_rate_limited,
			COUNT(*) FILTER (WHERE provider_error_code = 'timeout') AS attempt_timeout,
			AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL AND latency_ms > 0) AS avg_attempt_latency_ms
		FROM generation_attempts a
		WHERE attempt_no > 0
		  AND ($1::timestamptz IS NULL OR created_at >= $1)
		  AND ($2::timestamptz IS NULL OR created_at <= $2)
		  AND ($3 = 0 OR EXISTS (
				SELECT 1 FROM generation_jobs j WHERE j.id = a.job_id AND j.user_id = $3
		  ))
	`, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), filter.UserID).Scan(
		&stats.AttemptTotal,
		&stats.JobRecovered,
		&stats.AttemptRunning,
		&stats.AttemptSucceeded,
		&stats.AttemptFailed,
		&stats.AttemptRecovered,
		&stats.AttemptRateLimited,
		&stats.AttemptTimeout,
		&avgLatency,
	)
	if avgLatency.Valid {
		stats.AvgAttemptLatencyMS = int64(avgLatency.Float64)
	}
	stats.Providers = queryStatsBreakdown(ctx, database, `
		SELECT
			COALESCE(NULLIF(provider, ''), 'unknown') AS name,
			COUNT(*) FILTER (WHERE status = 'running' AND finished_at IS NULL) AS attempt_running,
			COUNT(*) AS attempt_total,
			COUNT(*) FILTER (WHERE status = 'succeeded') AS attempt_succeeded,
			COUNT(*) FILTER (WHERE status = 'failed') AS attempt_failed,
			COUNT(*) FILTER (WHERE provider_error_code = 'worker_recovered') AS attempt_recovered,
			COUNT(*) FILTER (WHERE provider_error_code = 'rate_limited') AS attempt_rate_limited,
			COUNT(*) FILTER (WHERE provider_error_code = 'timeout') AS attempt_timeout,
			AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL AND latency_ms > 0) AS avg_attempt_latency_ms
		FROM generation_attempts a
		WHERE attempt_no > 0
		  AND ($1::timestamptz IS NULL OR created_at >= $1)
		  AND ($2::timestamptz IS NULL OR created_at <= $2)
		  AND ($3 = 0 OR EXISTS (
				SELECT 1 FROM generation_jobs j WHERE j.id = a.job_id AND j.user_id = $3
		  ))
		GROUP BY COALESCE(NULLIF(provider, ''), 'unknown')
		ORDER BY COUNT(*) DESC, name ASC
		LIMIT $4
	`, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), filter.UserID, groupLimit)
	stats.KeyAliases = queryStatsBreakdown(ctx, database, `
		SELECT
			COALESCE(NULLIF(key_alias, ''), 'unassigned') AS name,
			COUNT(*) FILTER (WHERE status = 'running' AND finished_at IS NULL) AS attempt_running,
			COUNT(*) AS attempt_total,
			COUNT(*) FILTER (WHERE status = 'succeeded') AS attempt_succeeded,
			COUNT(*) FILTER (WHERE status = 'failed') AS attempt_failed,
			COUNT(*) FILTER (WHERE provider_error_code = 'worker_recovered') AS attempt_recovered,
			COUNT(*) FILTER (WHERE provider_error_code = 'rate_limited') AS attempt_rate_limited,
			COUNT(*) FILTER (WHERE provider_error_code = 'timeout') AS attempt_timeout,
			AVG(latency_ms) FILTER (WHERE latency_ms IS NOT NULL AND latency_ms > 0) AS avg_attempt_latency_ms
		FROM generation_attempts a
		WHERE attempt_no > 0
		  AND ($1::timestamptz IS NULL OR created_at >= $1)
		  AND ($2::timestamptz IS NULL OR created_at <= $2)
		  AND ($3 = 0 OR EXISTS (
				SELECT 1 FROM generation_jobs j WHERE j.id = a.job_id AND j.user_id = $3
		  ))
		GROUP BY COALESCE(NULLIF(key_alias, ''), 'unassigned')
		ORDER BY COUNT(*) DESC, name ASC
		LIMIT $4
	`, nullableTime(filter.CreatedFrom), nullableTime(filter.CreatedTo), filter.UserID, groupLimit)
	return stats
}

func queryStatsBreakdown(ctx context.Context, database *sql.DB, query string, args ...any) []StatsBreakdown {
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return []StatsBreakdown{}
	}
	defer rows.Close()

	items := make([]StatsBreakdown, 0)
	for rows.Next() {
		var (
			item       StatsBreakdown
			avgLatency sql.NullFloat64
		)
		if err := rows.Scan(
			&item.Name,
			&item.AttemptRunning,
			&item.AttemptTotal,
			&item.AttemptSucceeded,
			&item.AttemptFailed,
			&item.AttemptRecovered,
			&item.AttemptRateLimited,
			&item.AttemptTimeout,
			&avgLatency,
		); err != nil {
			continue
		}
		if avgLatency.Valid {
			item.AvgAttemptLatencyMS = int64(avgLatency.Float64)
		}
		items = append(items, item)
	}
	return items
}
