package aigwsvc

import (
	"encoding/json"
	"os"
	"strings"
	"time"

	jobpkg "nuoying-ai/backend/internal/job"
)

const (
	ErrorCodeRateLimited   = "rate_limited"
	ErrorCodeTimeout       = "timeout"
	ErrorCodeUpstream5xx   = "upstream_5xx"
	ErrorCodeAuthFailed    = "auth_failed"
	ErrorCodeBadRequest    = "bad_request"
	ErrorCodeContentFilter = "content_filtered"
	ErrorCodeUnknown       = "unknown"
)

type FailurePolicy struct {
	Code           string `json:"code"`
	Retryable      bool   `json:"retryable"`
	CooldownKey    bool   `json:"cooldown_key"`
	RefundPoints   bool   `json:"refund_points"`
	SuggestedModel string `json:"suggested_model,omitempty"`
}

type AttemptRecord struct {
	AttemptNo    int       `json:"attempt_no"`
	JobID        int64     `json:"job_id"`
	JobNo        string    `json:"job_no"`
	UserID       int64     `json:"user_id"`
	Provider     string    `json:"provider"`
	KeyAlias     string    `json:"key_alias"`
	QueueTier    string    `json:"queue_tier"`
	ModelName    string    `json:"model_name"`
	Status       string    `json:"status"`
	ErrorCode    string    `json:"error_code,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	Retryable    bool      `json:"retryable"`
	Compensated  bool      `json:"compensated"`
	Recovered    bool      `json:"recovered"`
	StartedAt    time.Time `json:"started_at"`
	FinishedAt   time.Time `json:"finished_at,omitempty"`
}

type CompensationRecord struct {
	JobID        int64     `json:"job_id"`
	JobNo        string    `json:"job_no"`
	UserID       int64     `json:"user_id"`
	RefundPoints int       `json:"refund_points"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

type ModelVariant struct {
	Alias      string   `json:"alias"`
	ModelName  string   `json:"model_name"`
	UseCase    string   `json:"use_case"`
	QueueTiers []string `json:"queue_tiers"`
	FallbackTo string   `json:"fallback_to,omitempty"`
}

type ProviderCatalog struct {
	Provider string         `json:"provider"`
	Variants []ModelVariant `json:"variants"`
}

type ModelCatalog struct {
	Providers []ProviderCatalog `json:"providers"`
}

type ProviderRequest struct {
	Provider   string  `json:"provider"`
	KeyAlias   string  `json:"key_alias"`
	ModelName  string  `json:"model_name"`
	JobID      int64   `json:"job_id"`
	JobNo      string  `json:"job_no"`
	UserID     int64   `json:"user_id"`
	TemplateID int64   `json:"template_id"`
	AssetIDs   []int64 `json:"asset_ids"`
	JobType    string  `json:"job_type"`
	QueueTier  string  `json:"queue_tier"`
}

type ProviderExecution struct {
	Status    string        `json:"status"`
	Message   string        `json:"message"`
	Policy    FailurePolicy `json:"policy"`
	LatencyMS int64         `json:"latency_ms"`
}

type MockProviderExecutor interface {
	Execute(req ProviderRequest, scenario string) ProviderExecution
}

type GeminiMockExecutor struct{}
type GrokMockExecutor struct{}
type DefaultMockExecutor struct {
	Provider string
}

func NewMockProviderExecutor(provider string) MockProviderExecutor {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "gemini":
		return GeminiMockExecutor{}
	case "grok":
		return GrokMockExecutor{}
	default:
		return DefaultMockExecutor{Provider: provider}
	}
}

func (GeminiMockExecutor) Execute(req ProviderRequest, scenario string) ProviderExecution {
	return buildProviderExecution("gemini", req, scenario)
}

func (GrokMockExecutor) Execute(req ProviderRequest, scenario string) ProviderExecution {
	return buildProviderExecution("grok", req, scenario)
}

func (e DefaultMockExecutor) Execute(req ProviderRequest, scenario string) ProviderExecution {
	provider := strings.TrimSpace(e.Provider)
	if provider == "" {
		provider = strings.TrimSpace(req.Provider)
	}
	return buildProviderExecution(provider, req, scenario)
}

func buildProviderExecution(provider string, req ProviderRequest, scenario string) ProviderExecution {
	normalizedProvider := strings.ToLower(strings.TrimSpace(provider))
	normalizedScenario := NormalizeScenario(scenario)
	modelName := strings.TrimSpace(req.ModelName)
	if modelName == "" {
		modelName = "unknown-model"
	}
	if normalizedScenario == "success" {
		return ProviderExecution{
			Status:    "succeeded",
			Message:   normalizedProvider + " accepted " + modelName + " and returned rendered image assets",
			LatencyMS: syntheticLatencyMS(normalizedProvider, normalizedScenario),
		}
	}
	message := providerFailureMessage(normalizedProvider, normalizedScenario)
	policy := ClassifyFailure(message)
	if policy.SuggestedModel == "" {
		policy.SuggestedModel = suggestFallbackModel(normalizedProvider, modelName)
	}
	return ProviderExecution{
		Status:    "failed",
		Message:   message,
		Policy:    policy,
		LatencyMS: syntheticLatencyMS(normalizedProvider, normalizedScenario),
	}
}

func BuildSimulationProviderRequest(jobID int64, jobNo, provider, keyAlias, modelName, queueTier string) ProviderRequest {
	return ProviderRequest{
		Provider:  strings.TrimSpace(provider),
		KeyAlias:  strings.TrimSpace(keyAlias),
		ModelName: strings.TrimSpace(modelName),
		JobID:     jobID,
		JobNo:     jobNo,
		QueueTier: strings.TrimSpace(queueTier),
	}
}

func LoadModelCatalog(path string) ModelCatalog {
	rawPath := strings.TrimSpace(path)
	if rawPath == "" {
		return DefaultModelCatalog()
	}
	payload, err := os.ReadFile(rawPath)
	if err != nil {
		return DefaultModelCatalog()
	}
	var catalog ModelCatalog
	if err := json.Unmarshal(payload, &catalog); err != nil || len(catalog.Providers) == 0 {
		return DefaultModelCatalog()
	}
	return catalog
}

func DefaultModelCatalog() ModelCatalog {
	return ModelCatalog{Providers: []ProviderCatalog{
		{
			Provider: "gemini",
			Variants: []ModelVariant{
				{Alias: "preview", ModelName: "gemini-2.5-flash-image", UseCase: "大量预览图", QueueTiers: []string{"trial", "paid"}, FallbackTo: "gemini-3.1-flash-image-preview"},
				{Alias: "preview_backup", ModelName: "gemini-3.1-flash-image-preview", UseCase: "预览降级与灰度模型", QueueTiers: []string{"paid", "trial"}, FallbackTo: "gemini-2.5-flash-image"},
				{Alias: "hd", ModelName: "gemini-3-pro-image-preview", UseCase: "高清与打印版", QueueTiers: []string{"paid"}, FallbackTo: "gemini-2.5-flash-image"},
			},
		},
		{
			Provider: "grok",
			Variants: []ModelVariant{
				{Alias: "preview", ModelName: "grok-imagine-image", UseCase: "创意风格预览", QueueTiers: []string{"trial", "paid"}, FallbackTo: "grok-imagine-image"},
				{Alias: "hd", ModelName: "grok-imagine-image", UseCase: "创意高质量图像生成", QueueTiers: []string{"paid"}, FallbackTo: "grok-imagine-image"},
			},
		},
	}}
}

func ResolveModelName(catalog ModelCatalog, provider, alias, fallback string) string {
	provider = strings.ToLower(strings.TrimSpace(provider))
	alias = strings.ToLower(strings.TrimSpace(alias))
	for _, item := range catalog.Providers {
		if strings.ToLower(strings.TrimSpace(item.Provider)) != provider {
			continue
		}
		for _, variant := range item.Variants {
			if strings.ToLower(strings.TrimSpace(variant.Alias)) == alias {
				return variant.ModelName
			}
		}
	}
	return strings.TrimSpace(fallback)
}

func BuildProviderRequest(provider string, item jobpkg.Item) ProviderRequest {
	assetIDs := make([]int64, 0, len(item.GroomAssetIDs)+len(item.BrideAssetIDs))
	assetIDs = append(assetIDs, item.GroomAssetIDs...)
	assetIDs = append(assetIDs, item.BrideAssetIDs...)
	return ProviderRequest{
		Provider:   strings.TrimSpace(provider),
		KeyAlias:   item.CurrentKeyAlias,
		ModelName:  item.ModelTarget,
		JobID:      item.ID,
		JobNo:      item.JobNo,
		UserID:     item.UserID,
		TemplateID: item.TemplateID,
		AssetIDs:   assetIDs,
		JobType:    item.JobType,
		QueueTier:  item.QueueTier,
	}
}

func ClassifyFailure(message string) FailurePolicy {
	normalized := strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(normalized, "429"), strings.Contains(normalized, "rate"), strings.Contains(normalized, "quota"):
		return FailurePolicy{Code: ErrorCodeRateLimited, Retryable: true, CooldownKey: true, RefundPoints: false}
	case strings.Contains(normalized, "timeout"), strings.Contains(normalized, "deadline"):
		return FailurePolicy{Code: ErrorCodeTimeout, Retryable: true, CooldownKey: true, RefundPoints: false}
	case strings.Contains(normalized, "500"), strings.Contains(normalized, "502"), strings.Contains(normalized, "503"), strings.Contains(normalized, "504"):
		return FailurePolicy{Code: ErrorCodeUpstream5xx, Retryable: true, CooldownKey: true, RefundPoints: false}
	case strings.Contains(normalized, "auth"), strings.Contains(normalized, "api key"), strings.Contains(normalized, "permission"):
		return FailurePolicy{Code: ErrorCodeAuthFailed, Retryable: false, CooldownKey: true, RefundPoints: true}
	case strings.Contains(normalized, "filter"), strings.Contains(normalized, "safety"):
		return FailurePolicy{Code: ErrorCodeContentFilter, Retryable: false, CooldownKey: false, RefundPoints: true}
	case strings.Contains(normalized, "invalid"), strings.Contains(normalized, "bad request"):
		return FailurePolicy{Code: ErrorCodeBadRequest, Retryable: false, CooldownKey: false, RefundPoints: true}
	default:
		return FailurePolicy{Code: ErrorCodeUnknown, Retryable: false, CooldownKey: false, RefundPoints: true}
	}
}

type SimulationRequest struct {
	Provider   string `json:"provider"`
	QueueTier  string `json:"queue_tier"`
	ModelAlias string `json:"model_alias"`
	Scenario   string `json:"scenario"`
	UsePoints  bool   `json:"use_points"`
	AutoRetry  bool   `json:"auto_retry"`
}

type SimulationResult struct {
	JobID        int64               `json:"job_id"`
	JobNo        string              `json:"job_no"`
	Provider     string              `json:"provider"`
	QueueTier    string              `json:"queue_tier"`
	ModelName    string              `json:"model_name"`
	Scenario     string              `json:"scenario"`
	FinalStatus  string              `json:"final_status"`
	RetryCount   int                 `json:"retry_count"`
	AttemptKeys  []string            `json:"attempt_keys"`
	Attempts     []AttemptRecord     `json:"attempts"`
	Compensation *CompensationRecord `json:"compensation,omitempty"`
	Message      string              `json:"message"`
}

func NormalizeScenario(raw string) string {
	scenario := strings.ToLower(strings.TrimSpace(raw))
	switch scenario {
	case "success", ErrorCodeRateLimited, ErrorCodeTimeout, ErrorCodeUpstream5xx, ErrorCodeAuthFailed, ErrorCodeBadRequest, ErrorCodeContentFilter:
		return scenario
	default:
		if scenario == "" {
			return "success"
		}
		return ErrorCodeUnknown
	}
}

func failureMessageByScenario(scenario string) string {
	switch NormalizeScenario(scenario) {
	case ErrorCodeRateLimited:
		return "429 rate limit from upstream provider"
	case ErrorCodeTimeout:
		return "upstream timeout while generating image"
	case ErrorCodeUpstream5xx:
		return "503 upstream service unavailable"
	case ErrorCodeAuthFailed:
		return "provider auth failed for api key"
	case ErrorCodeBadRequest:
		return "bad request payload rejected by provider"
	case ErrorCodeContentFilter:
		return "content filtered by provider safety policy"
	case ErrorCodeUnknown:
		return "unknown provider error"
	default:
		return "success"
	}
}

func providerFailureMessage(provider, scenario string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "gemini":
		switch NormalizeScenario(scenario) {
		case ErrorCodeRateLimited:
			return "gemini returned 429 quota exceeded for image generation"
		case ErrorCodeTimeout:
			return "gemini image generation timeout on render worker"
		case ErrorCodeUpstream5xx:
			return "gemini upstream 503 while composing wedding scene"
		case ErrorCodeAuthFailed:
			return "gemini api key auth failed or permission denied"
		case ErrorCodeBadRequest:
			return "gemini rejected invalid prompt or payload"
		case ErrorCodeContentFilter:
			return "gemini safety filter blocked the request"
		default:
			return failureMessageByScenario(scenario)
		}
	case "grok":
		switch NormalizeScenario(scenario) {
		case ErrorCodeRateLimited:
			return "grok returned 429 rate limited for imagine image"
		case ErrorCodeTimeout:
			return "grok imagine timed out while generating preview"
		case ErrorCodeUpstream5xx:
			return "grok upstream 502 temporary unavailable"
		case ErrorCodeAuthFailed:
			return "grok api key auth failed or scope mismatch"
		case ErrorCodeBadRequest:
			return "grok rejected invalid image generation payload"
		case ErrorCodeContentFilter:
			return "grok moderation blocked the requested content"
		default:
			return failureMessageByScenario(scenario)
		}
	default:
		return failureMessageByScenario(scenario)
	}
}

func syntheticLatencyMS(provider, scenario string) int64 {
	switch NormalizeScenario(scenario) {
	case "success":
		if strings.EqualFold(provider, "grok") {
			return 1600
		}
		return 1200
	case ErrorCodeRateLimited:
		return 180
	case ErrorCodeTimeout:
		if strings.EqualFold(provider, "grok") {
			return 4200
		}
		return 3600
	case ErrorCodeUpstream5xx:
		return 800
	case ErrorCodeAuthFailed:
		return 140
	case ErrorCodeBadRequest:
		return 220
	case ErrorCodeContentFilter:
		return 260
	default:
		return 500
	}
}

func suggestFallbackModel(provider, modelName string) string {
	normalizedProvider := strings.ToLower(strings.TrimSpace(provider))
	normalizedModel := strings.ToLower(strings.TrimSpace(modelName))
	switch normalizedProvider {
	case "gemini":
		switch {
		case strings.Contains(normalizedModel, "3-pro"):
			return "gemini-2.5-flash-image"
		case strings.Contains(normalizedModel, "2.5-flash"):
			return "gemini-3.1-flash-image-preview"
		default:
			return "gemini-2.5-flash-image"
		}
	case "grok":
		return "grok-imagine-image"
	default:
		return strings.TrimSpace(modelName)
	}
}
