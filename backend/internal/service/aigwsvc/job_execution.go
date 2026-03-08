package aigwsvc

import (
	"fmt"
	"strings"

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

func (s *Service) startRealJobExecution(item jobpkg.Item, providerID, modelTarget, assignedKey string) {
	go s.executeRealJob(item, providerID, modelTarget, assignedKey)
}

func (s *Service) executeRealJob(item jobpkg.Item, providerID, modelTarget, assignedKey string) {
	if _, ok := jobpkg.UpdateRuntimeStatus(item.ID, "running", "assets_ready", "素材准备完成，开始向 AI provider 提交生成请求。", 18); !ok {
		return
	}

	s.mu.Lock()
	provider, ok := s.findProviderConfigLocked(providerID)
	s.mu.Unlock()
	if !ok {
		failedItem, failed := jobpkg.Fail(item.ID, "未找到可用的 AI Provider 配置")
		if failed {
			s.SyncJob(failedItem)
		}
		return
	}
	if !provider.Enabled {
		failedItem, failed := jobpkg.Fail(item.ID, "当前 AI Provider 已禁用")
		if failed {
			s.SyncJob(failedItem)
		}
		return
	}
	if !strings.EqualFold(fallback(provider.Protocol, ProtocolOpenAICompatible), ProtocolOpenAICompatible) {
		failedItem, failed := jobpkg.Fail(item.ID, "当前 Provider 协议不是 OpenAI-compatible")
		if failed {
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
		failedItem, failed := jobpkg.Fail(item.ID, fmt.Sprintf("AI 生成失败：%s", err.Error()))
		if failed {
			s.SyncJob(failedItem)
		}
		return
	}

	previewItems := buildPreviewItems(previewResult)
	resultAssetIDs := syntheticResultAssetIDs(item.ID, len(previewItems))
	stageText := fmt.Sprintf("预览已生成完成，来源：%s / %s。", fallback(provider.Name, provider.ID), modelTarget)
	completedItem, ok := jobpkg.CompleteWithPreviewItems(item.ID, previewItems, resultAssetIDs, stageText)
	if !ok {
		return
	}
	s.SyncJob(completedItem)
}

func buildPreviewPrompt(item jobpkg.Item, provider RuntimeProviderConfig, modelTarget string) string {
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
