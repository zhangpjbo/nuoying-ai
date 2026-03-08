package job

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/persistence"
)

type CreateRequest struct {
	TemplateID            int64   `json:"template_id"`
	GroomAssetIDs         []int64 `json:"groom_asset_ids"`
	BrideAssetIDs         []int64 `json:"bride_asset_ids"`
	SelectedResultAssetID int64   `json:"selected_result_asset_id,omitempty"`
	RefinementLevel       string  `json:"refinement_level,omitempty"`
	JobType               string  `json:"job_type"`
	UsePackageEntitlement bool    `json:"use_package_entitlement"`
	UsePoints             bool    `json:"use_points"`
}

type PreviewItem struct {
	Code        string `json:"code"`
	AssetID     int64  `json:"asset_id,omitempty"`
	Name        string `json:"name"`
	Highlight   string `json:"highlight"`
	Description string `json:"description"`
	Score       string `json:"score"`
	ImageURL    string `json:"image_url,omitempty"`
}

type Item struct {
	ID                    int64         `json:"id"`
	UserID                int64         `json:"user_id"`
	JobNo                 string        `json:"job_no"`
	TemplateID            int64         `json:"template_id"`
	GroomAssetIDs         []int64       `json:"groom_asset_ids"`
	BrideAssetIDs         []int64       `json:"bride_asset_ids"`
	SelectedResultAssetID int64         `json:"selected_result_asset_id,omitempty"`
	RefinementLevel       string        `json:"refinement_level,omitempty"`
	JobType               string        `json:"job_type"`
	UsePackageEntitlement bool          `json:"use_package_entitlement"`
	UsePoints             bool          `json:"use_points"`
	Priority              string        `json:"priority"`
	QueueTier             string        `json:"queue_tier,omitempty"`
	ModelTarget           string        `json:"model_target,omitempty"`
	CurrentKeyAlias       string        `json:"current_key_alias,omitempty"`
	ExecutionMode         string        `json:"execution_mode,omitempty"`
	ExternalManaged       bool          `json:"external_managed,omitempty"`
	Status                string        `json:"status"`
	AttemptCount          int           `json:"attempt_count,omitempty"`
	MaxAttempts           int           `json:"max_attempts,omitempty"`
	ErrorCode             string        `json:"error_code,omitempty"`
	ErrorMessage          string        `json:"error_message,omitempty"`
	NextRetryAt           time.Time     `json:"next_retry_at,omitempty"`
	Progress              int           `json:"progress"`
	Stage                 string        `json:"stage"`
	StageText             string        `json:"stage_text"`
	ResultAssetIDs        []int64       `json:"result_asset_ids"`
	PreviewItems          []PreviewItem `json:"preview_items"`
	StartedAt             time.Time     `json:"started_at,omitempty"`
	FinishedAt            time.Time     `json:"finished_at,omitempty"`
	LockedAt              time.Time     `json:"locked_at,omitempty"`
	WorkerID              string        `json:"worker_id,omitempty"`
	CreatedAt             time.Time     `json:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at"`
}

type AttemptFinish struct {
	Status          string   `json:"status,omitempty"`
	HTTPStatus      int      `json:"http_status,omitempty"`
	LatencyMS       int64    `json:"latency_ms,omitempty"`
	ErrorCode       string   `json:"error_code,omitempty"`
	ErrorMessage    string   `json:"error_message,omitempty"`
	ResponseExcerpt string   `json:"response_excerpt,omitempty"`
	OutputText      string   `json:"output_text,omitempty"`
	ImageURLs       []string `json:"image_urls,omitempty"`
}

type Attempt struct {
	ID                   int64           `json:"id"`
	JobID                int64           `json:"job_id"`
	JobNo                string          `json:"job_no,omitempty"`
	UserID               int64           `json:"user_id"`
	AttemptNo            int             `json:"attempt_no"`
	Provider             string          `json:"provider"`
	KeyAlias             string          `json:"key_alias,omitempty"`
	QueueTier            string          `json:"queue_tier,omitempty"`
	ModelName            string          `json:"model_name"`
	Status               string          `json:"status"`
	HTTPStatus           int             `json:"http_status,omitempty"`
	ProviderErrorCode    string          `json:"provider_error_code,omitempty"`
	ProviderErrorMessage string          `json:"provider_error_message,omitempty"`
	LatencyMS            int64           `json:"latency_ms,omitempty"`
	RequestPayload       json.RawMessage `json:"request_payload,omitempty"`
	ResponsePayload      json.RawMessage `json:"response_payload,omitempty"`
	Compensated          bool            `json:"compensated"`
	Recovered            bool            `json:"recovered"`
	StartedAt            time.Time       `json:"started_at,omitempty"`
	FinishedAt           time.Time       `json:"finished_at,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
}

type Event struct {
	ID        int64           `json:"id"`
	JobID      int64           `json:"job_id"`
	JobNo      string          `json:"job_no"`
	UserID     int64           `json:"user_id"`
	AttemptNo  int             `json:"attempt_no,omitempty"`
	EventType  string          `json:"event_type"`
	Summary    string          `json:"summary"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

type ListFilter struct {
	UserID      int64     `json:"user_id,omitempty"`
	Status      string    `json:"status,omitempty"`
	BeforeID    int64     `json:"before_id,omitempty"`
	CreatedFrom time.Time `json:"created_from,omitempty"`
	CreatedTo   time.Time `json:"created_to,omitempty"`
	Limit       int       `json:"limit,omitempty"`
}

type AttemptFilter struct {
	UserID             int64     `json:"user_id,omitempty"`
	JobID             int64     `json:"job_id,omitempty"`
	Status            string    `json:"status,omitempty"`
	Provider          string    `json:"provider,omitempty"`
	KeyAlias          string    `json:"key_alias,omitempty"`
	ProviderErrorCode string `json:"provider_error_code,omitempty"`
	BeforeID          int64     `json:"before_id,omitempty"`
	CreatedFrom       time.Time `json:"created_from,omitempty"`
	CreatedTo         time.Time `json:"created_to,omitempty"`
	Limit             int       `json:"limit,omitempty"`
}

type EventFilter struct {
	UserID      int64     `json:"user_id,omitempty"`
	JobID       int64     `json:"job_id,omitempty"`
	EventType   string    `json:"event_type,omitempty"`
	BeforeID    int64     `json:"before_id,omitempty"`
	CreatedFrom time.Time `json:"created_from,omitempty"`
	CreatedTo   time.Time `json:"created_to,omitempty"`
	Limit       int       `json:"limit,omitempty"`
}

type StatsFilter struct {
	UserID      int64     `json:"user_id,omitempty"`
	CreatedFrom time.Time `json:"created_from,omitempty"`
	CreatedTo   time.Time `json:"created_to,omitempty"`
	GroupLimit  int       `json:"group_limit,omitempty"`
}

type StatsBreakdown struct {
	Name                string `json:"name"`
	AttemptRunning      int64  `json:"attempt_running"`
	AttemptTotal        int64  `json:"attempt_total"`
	AttemptSucceeded    int64  `json:"attempt_succeeded"`
	AttemptFailed       int64  `json:"attempt_failed"`
	AttemptRecovered    int64  `json:"attempt_recovered"`
	AttemptRateLimited  int64  `json:"attempt_rate_limited"`
	AttemptTimeout      int64  `json:"attempt_timeout"`
	AvgAttemptLatencyMS int64  `json:"avg_attempt_latency_ms"`
}

type Stats struct {
	JobTotal              int64 `json:"job_total"`
	JobQueued             int64 `json:"job_queued"`
	JobRunning            int64 `json:"job_running"`
	JobSucceeded          int64 `json:"job_succeeded"`
	JobFailed             int64 `json:"job_failed"`
	JobRetried            int64 `json:"job_retried"`
	JobRecovered          int64 `json:"job_recovered"`
	AttemptTotal          int64 `json:"attempt_total"`
	AttemptRunning        int64 `json:"attempt_running"`
	AttemptSucceeded      int64 `json:"attempt_succeeded"`
	AttemptFailed         int64 `json:"attempt_failed"`
	AttemptRecovered      int64 `json:"attempt_recovered"`
	AttemptRateLimited    int64 `json:"attempt_rate_limited"`
	AttemptTimeout        int64 `json:"attempt_timeout"`
	AvgAttemptLatencyMS   int64 `json:"avg_attempt_latency_ms"`
	Providers             []StatsBreakdown `json:"providers,omitempty"`
	KeyAliases            []StatsBreakdown `json:"key_aliases,omitempty"`
}

var (
	jobMu     sync.Mutex
	jobAutoID int64 = 1
	jobs            = make(map[int64]Item)
)

func Create(req CreateRequest) (Item, error) {
	return CreateForUser(1, req)
}

func CreateForUser(userID int64, req CreateRequest) (Item, error) {
	if req.TemplateID <= 0 {
		return Item{}, fmt.Errorf("template_id is required")
	}
	jobType := strings.TrimSpace(req.JobType)
	if jobType == "" {
		jobType = "preview"
		req.JobType = jobType
	}
	if jobType == "preview" && (len(req.GroomAssetIDs) == 0 || len(req.BrideAssetIDs) == 0) {
		return Item{}, fmt.Errorf("groom_asset_ids and bride_asset_ids are required")
	}
	if jobType != "preview" && req.SelectedResultAssetID <= 0 {
		return Item{}, fmt.Errorf("selected_result_asset_id is required")
	}
	if userID <= 0 {
		userID = 1
	}
	if persistence.Enabled() {
		return createForUserInDB(userID, req)
	}

	jobMu.Lock()
	defer jobMu.Unlock()

	now := time.Now()
	item := Item{
		ID:                    jobAutoID,
		UserID:                userID,
		JobNo:                 fmt.Sprintf("JOB%v", now.UnixNano()),
		TemplateID:            req.TemplateID,
		GroomAssetIDs:         req.GroomAssetIDs,
		BrideAssetIDs:         req.BrideAssetIDs,
		JobType:               req.JobType,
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
	jobs[item.ID] = item
	jobAutoID++
	return item, nil
}

func SetDispatchMeta(id int64, queueTier, modelTarget, keyAlias string) (Item, bool) {
	if persistence.Enabled() {
		return setDispatchMetaInDB(id, queueTier, modelTarget, keyAlias)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
	if !ok {
		return Item{}, false
	}
	item.QueueTier = queueTier
	item.ModelTarget = modelTarget
	item.CurrentKeyAlias = keyAlias
	item.UpdatedAt = time.Now()
	jobs[id] = item
	return item, true
}

func SetExecutionMeta(id int64, executionMode string, externalManaged bool) (Item, bool) {
	if persistence.Enabled() {
		return setExecutionMetaInDB(id, executionMode, externalManaged)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
	if !ok {
		return Item{}, false
	}
	item.ExecutionMode = executionMode
	item.ExternalManaged = externalManaged
	item.UpdatedAt = time.Now()
	jobs[id] = item
	return item, true
}

func UpdateRuntimeStatus(id int64, status, stage, stageText string, progress int) (Item, bool) {
	if persistence.Enabled() {
		return updateRuntimeStatusInDB(id, status, stage, stageText, progress)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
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
	jobs[id] = item
	return item, true
}

func CompleteWithPreviewItems(id int64, previewItems []PreviewItem, resultAssetIDs []int64, stageText string) (Item, bool) {
	if persistence.Enabled() {
		return completeWithPreviewItemsInDB(id, previewItems, resultAssetIDs, stageText)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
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
	jobs[id] = item
	return item, true
}

func Fail(id int64, stageText string) (Item, bool) {
	if persistence.Enabled() {
		return failInDB(id, stageText)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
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
	jobs[id] = item
	return item, true
}

func Get(id int64) (Item, bool) {
	if persistence.Enabled() {
		return getFromDB(id)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
	if !ok {
		return Item{}, false
	}
	if !item.ExternalManaged {
		item = advance(item)
	}
	jobs[id] = item
	return item, true
}

func ListQueued(limit int) []Item {
	if persistence.Enabled() {
		return listQueuedFromDB(limit)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	items := make([]Item, 0)
	for _, item := range jobs {
		if strings.EqualFold(strings.TrimSpace(item.Status), "queued") {
			items = append(items, item)
		}
	}
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func ClaimNextQueued(workerID string) (Item, bool) {
	if persistence.Enabled() {
		return claimNextQueuedFromDB(workerID)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	for _, item := range jobs {
		if strings.EqualFold(strings.TrimSpace(item.Status), "queued") {
			return item, true
		}
	}
	return Item{}, false
}

func ReleaseClaim(id int64) bool {
	if persistence.Enabled() {
		return releaseClaimInDB(id)
	}
	return true
}

func RecoverStaleRunning(timeout time.Duration) int {
	if persistence.Enabled() {
		return recoverStaleRunningInDB(timeout)
	}
	return 0
}

func HeartbeatClaim(id int64, workerID string) bool {
	if persistence.Enabled() {
		return heartbeatClaimInDB(id, workerID)
	}
	return true
}

func MarkAttemptStarted(id int64) (Item, bool) {
	if persistence.Enabled() {
		return markAttemptStartedInDB(id)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
	if !ok {
		return Item{}, false
	}
	item.AttemptCount++
	item.ErrorCode = ""
	item.ErrorMessage = ""
	item.NextRetryAt = time.Time{}
	item.UpdatedAt = time.Now()
	jobs[id] = item
	return item, true
}

func ScheduleRetry(id int64, errorCode, errorMessage string, backoff time.Duration) (Item, bool) {
	if persistence.Enabled() {
		return scheduleRetryInDB(id, errorCode, errorMessage, backoff)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	item, ok := jobs[id]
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
	jobs[id] = item
	return item, true
}

func FinishAttempt(item Item, finish AttemptFinish) bool {
	if persistence.Enabled() {
		return finishGenerationAttemptRecord(item, finish)
	}
	return true
}

func ListAttempts(jobID int64) []Attempt {
	if persistence.Enabled() {
		return listAttemptsFromDB(jobID)
	}
	return []Attempt{}
}

func ListEvents(jobID int64) []Event {
	if persistence.Enabled() {
		return listEventsFromDB(jobID)
	}
	return []Event{}
}

func List(filter ListFilter) []Item {
	if persistence.Enabled() {
		return listFromDBWithFilter(filter)
	}
	jobMu.Lock()
	defer jobMu.Unlock()
	items := make([]Item, 0, len(jobs))
	for _, item := range jobs {
		if filter.UserID > 0 && item.UserID != filter.UserID {
			continue
		}
		if strings.TrimSpace(filter.Status) != "" && !strings.EqualFold(strings.TrimSpace(item.Status), strings.TrimSpace(filter.Status)) {
			continue
		}
		items = append(items, item)
	}
	if filter.Limit > 0 && len(items) > filter.Limit {
		items = items[:filter.Limit]
	}
	return items
}

func SearchAttempts(filter AttemptFilter) []Attempt {
	if persistence.Enabled() {
		return searchAttemptsFromDB(filter)
	}
	return []Attempt{}
}

func SearchEvents(filter EventFilter) []Event {
	if persistence.Enabled() {
		return searchEventsFromDB(filter)
	}
	return []Event{}
}

func ListOverviewJobs(userID int64, limit int) []Item {
	if persistence.Enabled() {
		return listFromDBWithFilter(ListFilter{UserID: userID, Limit: limit})
	}
	return List(ListFilter{UserID: userID, Limit: limit})
}

func ListOverviewAttempts(userID int64, limit int) []Attempt {
	if persistence.Enabled() {
		return searchAttemptsFromDB(AttemptFilter{Limit: limit, UserID: userID})
	}
	return []Attempt{}
}

func GetStats(filter StatsFilter) Stats {
	if persistence.Enabled() {
		return getStatsFromDB(filter)
	}
	return Stats{}
}

func resolvePriority(req CreateRequest) string {
	if req.UsePackageEntitlement || req.UsePoints {
		return "paid"
	}
	return "trial"
}

func advance(item Item) Item {
	elapsed := time.Since(item.CreatedAt)
	item.UpdatedAt = time.Now()

	switch {
	case elapsed < 2*time.Second:
		item.Status = "queued"
		item.Progress = 18
		item.Stage = "assets_ready"
		item.StageText = "素材准备完成，系统正在建立人物一致性特征。"
	case elapsed < 4*time.Second:
		item.Status = "running"
		item.Progress = 46
		item.Stage = "face_alignment"
		item.StageText = "人物一致性分析中，正在匹配双方神态和五官特征。"
	case elapsed < 6*time.Second:
		item.Status = "running"
		item.Progress = 78
		item.Stage = "scene_composing"
		item.StageText = "场景与服装合成中，正在输出婚照预览。"
	default:
		item.Status = "succeeded"
		item.Progress = 100
		item.Stage = "completed"
		item.StageText = "预览已生成完成，请选择最满意的一张继续精修。"
		item.ResultAssetIDs = []int64{9001, 9002, 9003, 9004}
		item.PreviewItems = []PreviewItem{
			{Code: "result-a", Name: "方案 A", Highlight: "像本人", Description: "人物一致性自然，适合直接精修。", Score: "92%"},
			{Code: "result-b", Name: "方案 B", Highlight: "氛围感强", Description: "光影和场景氛围更突出，适合做主视觉。", Score: "89%"},
			{Code: "result-c", Name: "方案 C", Highlight: "构图稳定", Description: "整体构图均衡，适合继续做细节增强。", Score: "90%"},
			{Code: "result-d", Name: "方案 D", Highlight: "服装细节好", Description: "服装纹理和配饰表现更完整，适合精修放大。", Score: "88%"},
		}
	}

	return item
}
