package job

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type CreateRequest struct {
	TemplateID            int64   `json:"template_id"`
	GroomAssetIDs         []int64 `json:"groom_asset_ids"`
	BrideAssetIDs         []int64 `json:"bride_asset_ids"`
	JobType               string  `json:"job_type"`
	UsePackageEntitlement bool    `json:"use_package_entitlement"`
	UsePoints             bool    `json:"use_points"`
}

type PreviewItem struct {
	Code        string `json:"code"`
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
	Progress              int           `json:"progress"`
	Stage                 string        `json:"stage"`
	StageText             string        `json:"stage_text"`
	ResultAssetIDs        []int64       `json:"result_asset_ids"`
	PreviewItems          []PreviewItem `json:"preview_items"`
	CreatedAt             time.Time     `json:"created_at"`
	UpdatedAt             time.Time     `json:"updated_at"`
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
	if len(req.GroomAssetIDs) == 0 || len(req.BrideAssetIDs) == 0 {
		return Item{}, fmt.Errorf("groom_asset_ids and bride_asset_ids are required")
	}
	if req.JobType == "" {
		req.JobType = "preview"
	}
	if userID <= 0 {
		userID = 1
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
		item.StageText = "场景与服饰合成中，正在输出婚照预览。"
	default:
		item.Status = "succeeded"
		item.Progress = 100
		item.Stage = "completed"
		item.StageText = "预览已生成完成，请选择最满意的一张继续精修。"
		item.ResultAssetIDs = []int64{9001, 9002, 9003, 9004}
		item.PreviewItems = []PreviewItem{
			{Code: "result-a", Name: "方案 A", Highlight: "像本人", Description: "人物一致性最自然，适合直接精修。", Score: "92%"},
			{Code: "result-b", Name: "方案 B", Highlight: "构图优先", Description: "构图更舒展，适合做封面和横版海报。", Score: "89%"},
			{Code: "result-c", Name: "方案 C", Highlight: "氛围最佳", Description: "氛围光影更强，适合社交平台分享。", Score: "90%"},
			{Code: "result-d", Name: "方案 D", Highlight: "打印推荐", Description: "构图稳定、留白充足，适合打印与相册排版。", Score: "88%"},
		}
	}

	return item
}
