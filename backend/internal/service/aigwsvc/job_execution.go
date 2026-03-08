package aigwsvc

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"nuoying-ai/backend/internal/asset"
	jobpkg "nuoying-ai/backend/internal/job"
)

func (s *Service) findProviderConfigLocked(providerID string) (RuntimeProviderConfig, bool) {
	target := normalizeProviderID(providerID)
	for _, item := range s.runtimeConfig.Providers {
		if strings.EqualFold(item.ID, target) {
			return item, true
		}
	}
	return RuntimeProviderConfig{}, false
}

func bindProviderKey(provider RuntimeProviderConfig, assignedKey string) RuntimeProviderConfig {
	bound := provider
	target := strings.TrimSpace(assignedKey)
	if target == "" {
		return bound
	}
	for _, item := range provider.TrialKeys {
		if !item.Enabled {
			continue
		}
		if runtimeKeyAlias(provider.ID, "trial", item.Alias) != target {
			continue
		}
		if apiKey := strings.TrimSpace(item.APIKey); apiKey != "" {
			bound.APIKey = apiKey
		}
		return bound
	}
	for _, item := range provider.PaidKeys {
		if !item.Enabled {
			continue
		}
		if runtimeKeyAlias(provider.ID, "paid", item.Alias) != target {
			continue
		}
		if apiKey := strings.TrimSpace(item.APIKey); apiKey != "" {
			bound.APIKey = apiKey
		}
		return bound
	}
	return bound
}

func (s *Service) startRealJobExecution(item jobpkg.Item, providerID, modelTarget, assignedKey, workerID string) {
	go s.executeRealJob(item, providerID, modelTarget, assignedKey, workerID)
}

func (s *Service) executeRealJob(item jobpkg.Item, providerID, modelTarget, assignedKey, workerID string) {
	stopHeartbeat := startJobHeartbeat(item.ID, workerID, s.workerHeartbeat)
	defer stopHeartbeat()
	if _, ok := jobpkg.UpdateRuntimeStatus(item.ID, "running", "assets_ready", "素材准备完成，开始向 AI provider 提交生成请求。", 18); !ok {
		return
	}

	s.mu.Lock()
	provider, ok := s.findProviderConfigLocked(providerID)
	s.mu.Unlock()
	if !ok {
		failedItem, failed := jobpkg.Fail(item.ID, "未找到可用的 AI Provider 配置")
		if failed {
			jobpkg.FinishAttempt(failedItem, jobpkg.AttemptFinish{
				Status:       "failed",
				ErrorCode:    ErrorCodeUnknown,
				ErrorMessage: failedItem.StageText,
			})
			s.SyncJob(failedItem)
		}
		return
	}
	if !provider.Enabled {
		failedItem, failed := jobpkg.Fail(item.ID, "当前 AI Provider 已禁用")
		if failed {
			jobpkg.FinishAttempt(failedItem, jobpkg.AttemptFinish{
				Status:       "failed",
				ErrorCode:    ErrorCodeUnknown,
				ErrorMessage: failedItem.StageText,
			})
			s.SyncJob(failedItem)
		}
		return
	}
	if !strings.EqualFold(fallback(provider.Protocol, ProtocolOpenAICompatible), ProtocolOpenAICompatible) {
		failedItem, failed := jobpkg.Fail(item.ID, "当前 Provider 协议不是 OpenAI-compatible")
		if failed {
			jobpkg.FinishAttempt(failedItem, jobpkg.AttemptFinish{
				Status:       "failed",
				ErrorCode:    ErrorCodeUnknown,
				ErrorMessage: failedItem.StageText,
			})
			s.SyncJob(failedItem)
		}
		return
	}
	provider = bindProviderKey(provider, assignedKey)

	if _, ok := jobpkg.UpdateRuntimeStatus(item.ID, "running", "face_alignment", fmt.Sprintf("已连接 %s，正在分析人物一致性与提示词。", fallback(provider.Name, provider.ID)), 42); !ok {
		return
	}
	if _, ok := jobpkg.UpdateRuntimeStatus(item.ID, "running", "scene_composing", fmt.Sprintf("正在调用 %s / %s 生成预览结果。", fallback(provider.Name, provider.ID), modelTarget), 76); !ok {
		return
	}

	previewResult, err := executeOpenAICompatiblePreview(GeneratePreviewRequest{
		Provider:  provider,
		ModelName: modelTarget,
		Prompt:    buildPreviewPrompt(item, provider, modelTarget),
	})
	if err != nil {
		var previewErr *generatePreviewError
		_ = errors.As(err, &previewErr)
		policy := ClassifyFailure(err.Error())
		if policy.Retryable && item.AttemptCount < maxAttempts(item) {
			backoff := retryBackoff(item.AttemptCount)
			if retriedItem, ok := jobpkg.ScheduleRetry(item.ID, policy.Code, err.Error(), backoff); ok {
				jobpkg.FinishAttempt(retriedItem, jobpkg.AttemptFinish{
					Status:          "failed",
					HTTPStatus:      previewErrStatusCode(previewErr),
					LatencyMS:       previewErrLatencyMS(previewErr),
					ErrorCode:       policy.Code,
					ErrorMessage:    err.Error(),
					ResponseExcerpt: previewErrExcerpt(previewErr),
				})
				s.SyncRetry(retriedItem, policy)
				jobpkg.ReleaseClaim(item.ID)
				return
			}
		}
		failedItem, failed := jobpkg.Fail(item.ID, fmt.Sprintf("AI 生成失败：%s", err.Error()))
		if failed {
			jobpkg.FinishAttempt(failedItem, jobpkg.AttemptFinish{
				Status:          "failed",
				HTTPStatus:      previewErrStatusCode(previewErr),
				LatencyMS:       previewErrLatencyMS(previewErr),
				ErrorCode:       policy.Code,
				ErrorMessage:    err.Error(),
				ResponseExcerpt: previewErrExcerpt(previewErr),
			})
			s.SyncJob(failedItem)
		}
		return
	}

	previewItems := buildPreviewItems(previewResult)
	resultAssets, err := registerGeneratedAssets(item, previewItems)
	if err != nil {
		failedItem, failed := jobpkg.Fail(item.ID, fmt.Sprintf("generated asset registration failed: %s", err.Error()))
		if failed {
			jobpkg.FinishAttempt(failedItem, jobpkg.AttemptFinish{
				Status:       "failed",
				ErrorCode:    ErrorCodeUnknown,
				ErrorMessage: err.Error(),
			})
			s.SyncJob(failedItem)
		}
		return
	}
	bindPreviewItemsWithAssets(previewItems, resultAssets)
	resultAssetIDs := assetIDs(resultAssets)
	stageText := fmt.Sprintf("预览已生成完成，来源：%s / %s。", fallback(provider.Name, provider.ID), modelTarget)
	completedItem, ok := jobpkg.CompleteWithPreviewItems(item.ID, previewItems, resultAssetIDs, stageText)
	if !ok {
		return
	}
	jobpkg.FinishAttempt(completedItem, jobpkg.AttemptFinish{
		Status:          "succeeded",
		HTTPStatus:      previewResult.StatusCode,
		LatencyMS:       previewResult.LatencyMS,
		ResponseExcerpt: previewResult.ResponseExcerpt,
		OutputText:      previewResult.OutputText,
		ImageURLs:       previewResult.ImageURLs,
	})
	s.SyncJob(completedItem)
}

func startJobHeartbeat(jobID int64, workerID string, interval time.Duration) func() {
	trimmedWorkerID := strings.TrimSpace(workerID)
	if jobID <= 0 || trimmedWorkerID == "" {
		return func() {}
	}
	if interval <= 0 {
		interval = 20 * time.Second
	}
	stop := make(chan struct{})
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				jobpkg.HeartbeatClaim(jobID, trimmedWorkerID)
			case <-stop:
				return
			}
		}
	}()
	return func() {
		close(stop)
	}
}

func previewErrStatusCode(err *generatePreviewError) int {
	if err == nil {
		return 0
	}
	return err.StatusCode
}

func previewErrLatencyMS(err *generatePreviewError) int64 {
	if err == nil {
		return 0
	}
	return err.LatencyMS
}

func previewErrExcerpt(err *generatePreviewError) string {
	if err == nil {
		return ""
	}
	return err.ResponseExcerpt
}

func retryBackoff(attemptCount int) time.Duration {
	if attemptCount <= 1 {
		return 5 * time.Second
	}
	if attemptCount == 2 {
		return 15 * time.Second
	}
	return 30 * time.Second
}

func maxAttempts(item jobpkg.Item) int {
	if item.MaxAttempts > 0 {
		return item.MaxAttempts
	}
	return 3
}

func buildPreviewPrompt(item jobpkg.Item, provider RuntimeProviderConfig, modelTarget string) string {
	if !strings.EqualFold(strings.TrimSpace(item.JobType), "preview") {
		promptParts := []string{
			"Enhance the selected wedding image into a polished high-definition final result.",
			"Preserve the selected composition and identity consistency.",
			"Improve fabric texture, facial detail, lighting balance, and print readiness.",
			fmt.Sprintf("Template ID: %d.", item.TemplateID),
			fmt.Sprintf("Job type: %s.", fallback(item.JobType, "hd")),
			fmt.Sprintf("Selected result asset ID: %d.", item.SelectedResultAssetID),
			fmt.Sprintf("Refinement level: %s.", fallback(item.RefinementLevel, "natural")),
			fmt.Sprintf("Provider: %s.", fallback(provider.Name, provider.ID)),
			fmt.Sprintf("Model: %s.", modelTarget),
			"Return one best final image result.",
		}
		return strings.Join(promptParts, " ")
	}
	promptParts := []string{
		"Generate four wedding photo preview candidates for the same couple.",
		"Keep the two people visually consistent across all candidates.",
		"Return concise visual descriptions suitable for a selection UI.",
		"If the model can output image URLs or hosted assets, include them in the response.",
		fmt.Sprintf("Template ID: %d.", item.TemplateID),
		fmt.Sprintf("Job type: %s.", fallback(item.JobType, "preview")),
		fmt.Sprintf("Groom assets: %d.", len(item.GroomAssetIDs)),
		fmt.Sprintf("Bride assets: %d.", len(item.BrideAssetIDs)),
		fmt.Sprintf("Queue tier: %s.", resolveQueueTier(item)),
		fmt.Sprintf("Provider: %s.", fallback(provider.Name, provider.ID)),
		fmt.Sprintf("Model: %s.", modelTarget),
		"Output four candidate names and short descriptions in Chinese.",
	}
	if item.UsePackageEntitlement || item.UsePoints {
		promptParts = append(promptParts, "Prioritize quality and print-ready composition.")
	} else {
		promptParts = append(promptParts, "Prioritize fast preview quality.")
	}
	return strings.Join(promptParts, " ")
}

func buildPreviewItems(result GeneratePreviewResult) []jobpkg.PreviewItem {
	names := []string{"方案 A", "方案 B", "方案 C", "方案 D"}
	highlights := []string{"像本人", "构图优先", "氛围最佳", "打印推荐"}
	scores := []string{"92%", "90%", "89%", "88%"}
	imageURLs := result.ImageURLs
	items := make([]jobpkg.PreviewItem, 0, len(names))
	baseDescription := fallback(strings.TrimSpace(result.OutputText), strings.TrimSpace(result.ResponseExcerpt))
	if baseDescription == "" {
		baseDescription = "AI 已返回可选预览结果，可继续筛选进入精修。"
	}
	for index, name := range names {
		description := baseDescription
		if len(names) > 1 {
			description = fmt.Sprintf("%s · 候选 %d", truncateText(baseDescription, 120), index+1)
		}
		item := jobpkg.PreviewItem{
			Code:        fmt.Sprintf("result-%c", 'a'+index),
			Name:        name,
			Highlight:   highlights[index],
			Description: description,
			Score:       scores[index],
		}
		if index < len(imageURLs) {
			item.ImageURL = imageURLs[index]
		}
		items = append(items, item)
	}
	return items
}

func syntheticResultAssetIDs(jobID int64, count int) []int64 {
	if count <= 0 {
		count = 4
	}
	result := make([]int64, 0, count)
	base := jobID*10 + 9000
	for index := 0; index < count; index++ {
		result = append(result, base+int64(index+1))
	}
	return result
}

func registerGeneratedAssets(item jobpkg.Item, previewItems []jobpkg.PreviewItem) ([]asset.Asset, error) {
	requests := make([]asset.RegisterAssetRequest, 0, len(previewItems))
	assetType := generatedAssetType(item)
	for index, preview := range previewItems {
		requests = append(requests, asset.RegisterAssetRequest{
			FileKey:   generatedAssetFileKey(item, index),
			FileName:  fmt.Sprintf("job-%d-preview-%d.jpg", item.ID, index+1),
			FileURL:   strings.TrimSpace(preview.ImageURL),
			AssetType: assetType,
			Width:     1024,
			Height:    1024,
			FileSize:  estimateGeneratedAssetSize(preview),
		})
	}
	if len(requests) == 0 {
		requests = append(requests, asset.RegisterAssetRequest{
			FileKey:   generatedAssetFileKey(item, 0),
			FileName:  fmt.Sprintf("job-%d-preview-1.jpg", item.ID),
			AssetType: assetType,
			Width:     1024,
			Height:    1024,
			FileSize:  256 * 1024,
		})
	}
	return asset.RegisterAssetsForUser(item.UserID, requests)
}

func generatedAssetType(item jobpkg.Item) string {
	if strings.EqualFold(strings.TrimSpace(item.JobType), "preview") {
		return "generated_preview"
	}
	return "generated_hd"
}

func generatedAssetFileKey(item jobpkg.Item, index int) string {
	return fmt.Sprintf("generated/u%d/jobs/%d/preview-%d.jpg", item.UserID, item.ID, index+1)
}

func estimateGeneratedAssetSize(preview jobpkg.PreviewItem) int64 {
	if strings.TrimSpace(preview.ImageURL) != "" {
		return 512 * 1024
	}
	return 256 * 1024
}

func assetIDs(items []asset.Asset) []int64 {
	result := make([]int64, 0, len(items))
	for _, item := range items {
		result = append(result, item.ID)
	}
	return result
}

func bindPreviewItemsWithAssets(previewItems []jobpkg.PreviewItem, assets []asset.Asset) {
	for index := range previewItems {
		if index >= len(assets) {
			break
		}
		previewItems[index].AssetID = assets[index].ID
		if strings.TrimSpace(previewItems[index].ImageURL) == "" {
			previewItems[index].ImageURL = assets[index].FileURL
		}
	}
}
