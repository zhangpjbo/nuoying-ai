package aigwsvc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ProviderTestRequest struct {
	ProviderID string                 `json:"provider_id"`
	Provider   *RuntimeProviderConfig `json:"provider,omitempty"`
	ModelAlias string                 `json:"model_alias"`
	Prompt     string                 `json:"prompt"`
	TestMode   string                 `json:"test_mode"`
}

type ProviderTestResult struct {
	ProviderID      string `json:"provider_id"`
	ProviderName    string `json:"provider_name"`
	BaseURL         string `json:"base_url"`
	TestMode        string `json:"test_mode"`
	ModelName       string `json:"model_name,omitempty"`
	StatusCode      int    `json:"status_code"`
	LatencyMS       int64  `json:"latency_ms"`
	ModelCount      int    `json:"model_count,omitempty"`
	ImageCount      int    `json:"image_count,omitempty"`
	OK              bool   `json:"ok"`
	Message         string `json:"message"`
	ResponseExcerpt string `json:"response_excerpt,omitempty"`
}

type GeneratePreviewRequest struct {
	Provider  RuntimeProviderConfig `json:"provider"`
	ModelName string                `json:"model_name"`
	Prompt    string                `json:"prompt"`
}

type GeneratePreviewResult struct {
	Provider        string   `json:"provider"`
	ModelName       string   `json:"model_name"`
	StatusCode      int      `json:"status_code,omitempty"`
	LatencyMS       int64    `json:"latency_ms,omitempty"`
	OutputText      string   `json:"output_text,omitempty"`
	ImageURLs       []string `json:"image_urls,omitempty"`
	ResponseExcerpt string   `json:"response_excerpt,omitempty"`
}

type generatePreviewError struct {
	StatusCode      int
	LatencyMS       int64
	ResponseExcerpt string
	Message         string
}

func (e *generatePreviewError) Error() string {
	if e == nil {
		return "preview execution failed"
	}
	if strings.TrimSpace(e.Message) != "" {
		return e.Message
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("upstream status %d", e.StatusCode)
	}
	return "preview execution failed"
}

type openAIImageAPIResult struct {
	StatusCode      int
	LatencyMS       int64
	ImageURLs       []string
	OutputText      string
	ResponseExcerpt string
}

func (s *Service) TestProvider(req ProviderTestRequest) (ProviderTestResult, error) {
	s.mu.Lock()
	provider, err := s.resolveProviderForTestLocked(req)
	s.mu.Unlock()
	if err != nil {
		return ProviderTestResult{}, err
	}
	return executeOpenAICompatibleTest(provider, req)
}

func (s *Service) resolveProviderForTestLocked(req ProviderTestRequest) (RuntimeProviderConfig, error) {
	if req.Provider != nil {
		normalized, err := NormalizeRuntimeConfig(RuntimeConfig{
			Enabled:         true,
			DefaultProvider: req.Provider.ID,
			CooldownSeconds: s.runtimeConfig.CooldownSeconds,
			ProbeLimit:      s.runtimeConfig.ProbeLimit,
			Providers:       []RuntimeProviderConfig{*req.Provider},
		}, s.baseConfig)
		if err != nil {
			return RuntimeProviderConfig{}, err
		}
		if len(normalized.Providers) == 0 {
			return RuntimeProviderConfig{}, fmt.Errorf("provider config is empty")
		}
		return normalized.Providers[0], nil
	}

	providerID := normalizeProviderID(req.ProviderID)
	if providerID == "" {
		providerID = s.runtimeConfig.DefaultProvider
	}
	for _, item := range s.runtimeConfig.Providers {
		if strings.EqualFold(item.ID, providerID) {
			return item, nil
		}
	}
	return RuntimeProviderConfig{}, fmt.Errorf("provider not found")
}

func executeOpenAICompatibleTest(provider RuntimeProviderConfig, req ProviderTestRequest) (ProviderTestResult, error) {
	mode := normalizeProviderTestMode(req.TestMode)
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	if baseURL == "" {
		return ProviderTestResult{}, fmt.Errorf("provider base_url is required")
	}

	result := ProviderTestResult{
		ProviderID:   provider.ID,
		ProviderName: provider.Name,
		BaseURL:      baseURL,
		TestMode:     mode,
		OK:           false,
	}

	client := &http.Client{Timeout: 20 * time.Second}
	startedAt := time.Now()

	switch mode {
	case "chat":
		modelName := resolveTestModelName(provider, req.ModelAlias)
		if modelName == "" {
			return ProviderTestResult{}, fmt.Errorf("provider model is required for chat test")
		}
		result.ModelName = modelName

		payload, err := json.Marshal(map[string]any{
			"model":       modelName,
			"messages":    []map[string]string{{"role": "user", "content": fallback(strings.TrimSpace(req.Prompt), "Reply with a short OK for connectivity verification.")}},
			"max_tokens":  32,
			"temperature": 0.2,
			"stream":      false,
		})
		if err != nil {
			return ProviderTestResult{}, err
		}

		httpReq, err := http.NewRequest(http.MethodPost, joinOpenAIURL(baseURL, "/chat/completions"), bytes.NewReader(payload))
		if err != nil {
			return ProviderTestResult{}, err
		}
		applyProviderHeaders(httpReq, provider)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(httpReq)
		if err != nil {
			result.LatencyMS = time.Since(startedAt).Milliseconds()
			result.Message = err.Error()
			return result, nil
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		result.StatusCode = resp.StatusCode
		result.LatencyMS = time.Since(startedAt).Milliseconds()
		result.ResponseExcerpt = extractChatExcerpt(body)
		result.OK = resp.StatusCode >= 200 && resp.StatusCode < 300
		if result.OK {
			result.Message = "chat/completions 请求成功"
		} else {
			result.Message = fallback(result.ResponseExcerpt, http.StatusText(resp.StatusCode))
		}
		return result, nil
	case "images":
		modelName := resolveTestModelName(provider, req.ModelAlias)
		if modelName == "" {
			return ProviderTestResult{}, fmt.Errorf("provider model is required for images test")
		}
		result.ModelName = modelName
		imageResult, err := executeOpenAICompatibleImages(provider, modelName, fallback(strings.TrimSpace(req.Prompt), "Generate a simple wedding photo test image with elegant lighting."), 1)
		if err != nil {
			return ProviderTestResult{}, err
		}
		result.StatusCode = imageResult.StatusCode
		result.LatencyMS = time.Since(startedAt).Milliseconds()
		result.ImageCount = len(imageResult.ImageURLs)
		result.ResponseExcerpt = imageResult.ResponseExcerpt
		result.OK = imageResult.StatusCode >= 200 && imageResult.StatusCode < 300
		if result.OK {
			result.Message = fmt.Sprintf("images/generations 请求成功，返回 %d 张图片", result.ImageCount)
		} else {
			result.Message = fallback(result.ResponseExcerpt, http.StatusText(imageResult.StatusCode))
		}
		return result, nil
	default:
		httpReq, err := http.NewRequest(http.MethodGet, joinOpenAIURL(baseURL, "/models"), nil)
		if err != nil {
			return ProviderTestResult{}, err
		}
		applyProviderHeaders(httpReq, provider)

		resp, err := client.Do(httpReq)
		if err != nil {
			result.LatencyMS = time.Since(startedAt).Milliseconds()
			result.Message = err.Error()
			return result, nil
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		result.StatusCode = resp.StatusCode
		result.LatencyMS = time.Since(startedAt).Milliseconds()
		result.ModelCount = countModels(body)
		result.ResponseExcerpt = truncateText(string(body), 300)
		result.OK = resp.StatusCode >= 200 && resp.StatusCode < 300
		if result.OK {
			result.Message = fmt.Sprintf("models 请求成功，返回 %d 个模型", result.ModelCount)
		} else {
			result.Message = fallback(result.ResponseExcerpt, http.StatusText(resp.StatusCode))
		}
		return result, nil
	}
}

func executeOpenAICompatiblePreview(req GeneratePreviewRequest) (GeneratePreviewResult, error) {
	provider := req.Provider
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	if baseURL == "" {
		return GeneratePreviewResult{}, fmt.Errorf("provider base_url is required")
	}

	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
		return GeneratePreviewResult{}, fmt.Errorf("model name is required")
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		prompt = "Generate a wedding photo preview."
	}

	if shouldUseImagesAPI(provider, modelName) {
		startedAt := time.Now()
		imageResult, err := executeOpenAICompatibleImages(provider, modelName, prompt, 4)
		if err != nil {
			imageResult, err = executeOpenAICompatibleImages(provider, modelName, prompt, 1)
			if err != nil {
				return GeneratePreviewResult{}, err
			}
		}
		if imageResult.LatencyMS <= 0 {
			imageResult.LatencyMS = time.Since(startedAt).Milliseconds()
		}
		return GeneratePreviewResult{
			Provider:        provider.ID,
			ModelName:       modelName,
			StatusCode:      imageResult.StatusCode,
			LatencyMS:       imageResult.LatencyMS,
			OutputText:      imageResult.OutputText,
			ImageURLs:       imageResult.ImageURLs,
			ResponseExcerpt: imageResult.ResponseExcerpt,
		}, nil
	}

	client := &http.Client{Timeout: 60 * time.Second}
	startedAt := time.Now()
	payload, err := json.Marshal(map[string]any{
		"model":       modelName,
		"messages":    []map[string]string{{"role": "user", "content": prompt}},
		"max_tokens":  512,
		"temperature": 0.6,
		"stream":      false,
	})
	if err != nil {
		return GeneratePreviewResult{}, err
	}

	httpReq, err := http.NewRequest(http.MethodPost, joinOpenAIURL(baseURL, "/chat/completions"), bytes.NewReader(payload))
	if err != nil {
		return GeneratePreviewResult{}, err
	}
	applyProviderHeaders(httpReq, provider)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		return GeneratePreviewResult{}, &generatePreviewError{
			LatencyMS: time.Since(startedAt).Milliseconds(),
			Message:   err.Error(),
		}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	latencyMS := time.Since(startedAt).Milliseconds()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GeneratePreviewResult{}, &generatePreviewError{
			StatusCode:      resp.StatusCode,
			LatencyMS:       latencyMS,
			ResponseExcerpt: truncateText(string(body), 300),
			Message:         fmt.Sprintf("upstream status %d: %s", resp.StatusCode, truncateText(string(body), 300)),
		}
	}

	return GeneratePreviewResult{
		Provider:        provider.ID,
		ModelName:       modelName,
		StatusCode:      resp.StatusCode,
		LatencyMS:       latencyMS,
		OutputText:      extractChatExcerpt(body),
		ImageURLs:       extractPossibleImageURLs(body),
		ResponseExcerpt: truncateText(string(body), 500),
	}, nil
}

func executeOpenAICompatibleImages(provider RuntimeProviderConfig, modelName, prompt string, imageCount int) (openAIImageAPIResult, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	if baseURL == "" {
		return openAIImageAPIResult{}, fmt.Errorf("provider base_url is required")
	}
	payload := map[string]any{
		"model":  strings.TrimSpace(modelName),
		"prompt": fallback(strings.TrimSpace(prompt), "Generate a wedding photo preview."),
		"n":      maxInt(imageCount, 1),
		"size":   "1024x1024",
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return openAIImageAPIResult{}, err
	}

	client := &http.Client{Timeout: 90 * time.Second}
	startedAt := time.Now()
	httpReq, err := http.NewRequest(http.MethodPost, joinOpenAIURL(baseURL, "/images/generations"), bytes.NewReader(raw))
	if err != nil {
		return openAIImageAPIResult{}, err
	}
	applyProviderHeaders(httpReq, provider)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		return openAIImageAPIResult{}, &generatePreviewError{
			LatencyMS: time.Since(startedAt).Milliseconds(),
			Message:   err.Error(),
		}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	result := openAIImageAPIResult{
		StatusCode:      resp.StatusCode,
		LatencyMS:       time.Since(startedAt).Milliseconds(),
		ResponseExcerpt: truncateText(string(body), 500),
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, &generatePreviewError{
			StatusCode:      resp.StatusCode,
			LatencyMS:       result.LatencyMS,
			ResponseExcerpt: truncateText(string(body), 300),
			Message:         fmt.Sprintf("upstream status %d: %s", resp.StatusCode, truncateText(string(body), 300)),
		}
	}
	result.ImageURLs, result.OutputText = extractGeneratedImages(body)
	return result, nil
}

func normalizeProviderTestMode(raw string) string {
	mode := strings.ToLower(strings.TrimSpace(raw))
	switch mode {
	case "chat", "images":
		return mode
	default:
		return "models"
	}
}

func resolveTestModelName(provider RuntimeProviderConfig, alias string) string {
	trimmedAlias := strings.ToLower(strings.TrimSpace(alias))
	if trimmedAlias == "" {
		trimmedAlias = "preview"
	}
	for _, item := range provider.Models {
		if strings.EqualFold(item.Alias, trimmedAlias) {
			return item.ModelName
		}
	}
	if len(provider.Models) > 0 {
		return provider.Models[0].ModelName
	}
	return ""
}

func resolveProviderAPIKey(provider RuntimeProviderConfig) string {
	if key := strings.TrimSpace(provider.APIKey); key != "" {
		return key
	}
	for _, item := range provider.PaidKeys {
		if item.Enabled && strings.TrimSpace(item.APIKey) != "" {
			return strings.TrimSpace(item.APIKey)
		}
	}
	for _, item := range provider.TrialKeys {
		if item.Enabled && strings.TrimSpace(item.APIKey) != "" {
			return strings.TrimSpace(item.APIKey)
		}
	}
	return ""
}

func applyProviderHeaders(req *http.Request, provider RuntimeProviderConfig) {
	for key, value := range provider.Headers {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			continue
		}
		req.Header.Set(key, value)
	}
	if req.Header.Get("Authorization") == "" {
		if apiKey := resolveProviderAPIKey(provider); apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
}

func joinOpenAIURL(baseURL, path string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return path
	}
	if strings.HasSuffix(base, path) {
		return base
	}
	return base + path
}

func shouldUseImagesAPI(provider RuntimeProviderConfig, modelName string) bool {
	name := strings.ToLower(strings.TrimSpace(modelName))
	imageHints := []string{"image", "flux", "sdxl", "dall-e", "seedream", "cogview", "recraft", "jimeng", "midjourney", "imagen"}
	for _, hint := range imageHints {
		if strings.Contains(name, hint) {
			return true
		}
	}
	for _, item := range provider.Models {
		if !strings.EqualFold(strings.TrimSpace(item.ModelName), strings.TrimSpace(modelName)) {
			continue
		}
		desc := strings.ToLower(strings.TrimSpace(item.Alias + " " + item.UseCase + " " + item.ModelName))
		if strings.Contains(desc, "image") || strings.Contains(desc, "图") || strings.Contains(desc, "绘") {
			return true
		}
	}
	return false
}

func extractChatExcerpt(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return truncateText(string(body), 300)
	}
	choices, ok := payload["choices"].([]any)
	if !ok || len(choices) == 0 {
		return truncateText(string(body), 300)
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return truncateText(string(body), 300)
	}
	message, ok := choice["message"].(map[string]any)
	if !ok {
		return truncateText(string(body), 300)
	}
	content, ok := message["content"].(string)
	if !ok {
		return truncateText(string(body), 300)
	}
	return truncateText(content, 300)
}

func extractGeneratedImages(body []byte) ([]string, string) {
	if len(body) == 0 {
		return nil, ""
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return extractPossibleImageURLs(body), truncateText(string(body), 300)
	}
	items, ok := payload["data"].([]any)
	if !ok || len(items) == 0 {
		return extractPossibleImageURLs(body), truncateText(string(body), 300)
	}
	urls := make([]string, 0, len(items))
	promptText := ""
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if promptText == "" {
			if revised, ok := item["revised_prompt"].(string); ok {
				promptText = truncateText(revised, 300)
			}
		}
		if url, ok := item["url"].(string); ok && strings.TrimSpace(url) != "" {
			urls = append(urls, strings.TrimSpace(url))
			continue
		}
		if b64, ok := item["b64_json"].(string); ok && strings.TrimSpace(b64) != "" {
			urls = append(urls, "data:image/png;base64,"+strings.TrimSpace(b64))
		}
	}
	return uniqueStrings(urls), promptText
}

func countModels(body []byte) int {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0
	}
	items, ok := payload["data"].([]any)
	if !ok {
		return 0
	}
	return len(items)
}

func truncateText(value string, max int) string {
	text := strings.TrimSpace(value)
	if len([]rune(text)) <= max {
		return text
	}
	runes := []rune(text)
	return string(runes[:max]) + "..."
}

func extractPossibleImageURLs(body []byte) []string {
	text := string(body)
	fragments := []string{}
	for _, part := range strings.FieldsFunc(text, func(r rune) bool {
		return r == '"' || r == '\'' || r == ' ' || r == '\n' || r == '\r' || r == '\t'
	}) {
		if strings.HasPrefix(part, "http://") || strings.HasPrefix(part, "https://") || strings.HasPrefix(part, "data:image/") {
			fragments = append(fragments, strings.TrimSpace(part))
		}
	}

	result := make([]string, 0, len(fragments))
	seen := map[string]bool{}
	for _, item := range fragments {
		trimmed := strings.TrimRight(item, ",}]>)")
		if seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		result = append(result, trimmed)
	}
	return result
}
