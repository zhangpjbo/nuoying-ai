package aigwsvc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"nuoying-ai/backend/internal/config"
)

const ProtocolOpenAICompatible = "openai-compatible"

type RuntimeKeyConfig struct {
	Alias                string   `json:"alias"`
	APIKey               string   `json:"api_key,omitempty"`
	Enabled              bool     `json:"enabled"`
	ModelAllowlist       []string `json:"model_allowlist,omitempty"`
	SoftConcurrencyLimit int      `json:"soft_concurrency_limit,omitempty"`
}

type RuntimeProviderConfig struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Protocol  string             `json:"protocol"`
	BaseURL   string             `json:"base_url,omitempty"`
	APIKey    string             `json:"api_key,omitempty"`
	Headers   map[string]string  `json:"headers,omitempty"`
	Enabled   bool               `json:"enabled"`
	Models    []ModelVariant     `json:"models"`
	TrialKeys []RuntimeKeyConfig `json:"trial_keys,omitempty"`
	PaidKeys  []RuntimeKeyConfig `json:"paid_keys,omitempty"`
}

type RuntimeConfig struct {
	Enabled         bool                    `json:"enabled"`
	DefaultProvider string                  `json:"default_provider"`
	CooldownSeconds int64                   `json:"cooldown_seconds"`
	ProbeLimit      int                     `json:"probe_limit"`
	Providers       []RuntimeProviderConfig `json:"providers"`
}

func LoadRuntimeConfig(ai config.AIConfig) RuntimeConfig {
	rawPath := strings.TrimSpace(ai.RuntimeConfigPath)
	if rawPath != "" {
		if payload, err := os.ReadFile(rawPath); err == nil {
			var runtimeCfg RuntimeConfig
			if err := json.Unmarshal(payload, &runtimeCfg); err == nil {
				if normalized, err := NormalizeRuntimeConfig(runtimeCfg, ai); err == nil {
					return normalized
				}
			}
		}
	}
	return DefaultRuntimeConfig(ai)
}

func SaveRuntimeConfig(path string, runtimeCfg RuntimeConfig, ai config.AIConfig) (RuntimeConfig, error) {
	normalized, err := NormalizeRuntimeConfig(runtimeCfg, ai)
	if err != nil {
		return RuntimeConfig{}, err
	}
	rawPath := strings.TrimSpace(path)
	if rawPath == "" {
		return RuntimeConfig{}, fmt.Errorf("runtime config path is required")
	}
	if err := os.MkdirAll(filepath.Dir(rawPath), 0o755); err != nil {
		return RuntimeConfig{}, err
	}
	payload, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return RuntimeConfig{}, err
	}
	payload = append(payload, '\n')
	if err := os.WriteFile(rawPath, payload, 0o600); err != nil {
		return RuntimeConfig{}, err
	}
	return normalized, nil
}

func DefaultRuntimeConfig(ai config.AIConfig) RuntimeConfig {
	catalog := LoadModelCatalog(ai.ModelMapPath)
	providers := make([]RuntimeProviderConfig, 0, len(catalog.Providers))
	defaultProvider := normalizeProviderID(ai.Provider)

	for index, item := range catalog.Providers {
		providerID := normalizeProviderID(item.Provider)
		if providerID == "" {
			providerID = fmt.Sprintf("provider-%d", index+1)
		}
		enabled := providerID == defaultProvider
		if defaultProvider == "" && index == 0 {
			enabled = true
			defaultProvider = providerID
		}
		providerCfg := RuntimeProviderConfig{
			ID:       providerID,
			Name:     fallback(strings.TrimSpace(item.Provider), providerID),
			Protocol: ProtocolOpenAICompatible,
			BaseURL:  "",
			APIKey:   "",
			Headers:  map[string]string{},
			Enabled:  enabled,
			Models:   append([]ModelVariant{}, item.Variants...),
		}
		if providerID == defaultProvider {
			providerCfg.TrialKeys = legacyRuntimeKeys(ai.TrialKeys, ai.SoftConcurrencyPerKey)
			providerCfg.PaidKeys = legacyRuntimeKeys(ai.PaidKeys, ai.SoftConcurrencyPerKey)
		}
		providers = append(providers, providerCfg)
	}

	if len(providers) == 0 {
		providerID := fallback(defaultProvider, "openai-main")
		providers = append(providers, RuntimeProviderConfig{
			ID:       providerID,
			Name:     fallback(ai.Provider, "OpenAI Compatible Provider"),
			Protocol: ProtocolOpenAICompatible,
			Enabled:  true,
			Models: []ModelVariant{
				{Alias: "preview", ModelName: fallback(ai.PreviewModel, "gpt-image-1"), UseCase: "预览图生成", QueueTiers: []string{"trial", "paid"}, FallbackTo: fallback(ai.HDModel, "gpt-image-1")},
				{Alias: "hd", ModelName: fallback(ai.HDModel, fallback(ai.PreviewModel, "gpt-image-1")), UseCase: "高清与打印图生成", QueueTiers: []string{"paid"}, FallbackTo: fallback(ai.PreviewModel, "gpt-image-1")},
			},
			TrialKeys: legacyRuntimeKeys(ai.TrialKeys, ai.SoftConcurrencyPerKey),
			PaidKeys:  legacyRuntimeKeys(ai.PaidKeys, ai.SoftConcurrencyPerKey),
		})
		defaultProvider = providerID
	}

	normalized, err := NormalizeRuntimeConfig(RuntimeConfig{
		Enabled:         ai.Enabled,
		DefaultProvider: defaultProvider,
		CooldownSeconds: ai.CooldownSeconds,
		ProbeLimit:      ai.ProbeLimit,
		Providers:       providers,
	}, ai)
	if err != nil {
		return RuntimeConfig{Enabled: ai.Enabled, DefaultProvider: defaultProvider, CooldownSeconds: ai.CooldownSeconds, ProbeLimit: ai.ProbeLimit, Providers: providers}
	}
	return normalized
}

func NormalizeRuntimeConfig(runtimeCfg RuntimeConfig, ai config.AIConfig) (RuntimeConfig, error) {
	normalized := RuntimeConfig{
		Enabled:         runtimeCfg.Enabled,
		DefaultProvider: normalizeProviderID(runtimeCfg.DefaultProvider),
		CooldownSeconds: runtimeCfg.CooldownSeconds,
		ProbeLimit:      runtimeCfg.ProbeLimit,
		Providers:       make([]RuntimeProviderConfig, 0, len(runtimeCfg.Providers)),
	}
	if normalized.CooldownSeconds <= 0 {
		normalized.CooldownSeconds = ai.CooldownSeconds
		if normalized.CooldownSeconds <= 0 {
			normalized.CooldownSeconds = 30
		}
	}
	if normalized.ProbeLimit <= 0 {
		normalized.ProbeLimit = ai.ProbeLimit
		if normalized.ProbeLimit <= 0 {
			normalized.ProbeLimit = 1
		}
	}

	seenProvider := map[string]bool{}
	firstEnabledProvider := ""
	for index, item := range runtimeCfg.Providers {
		providerID := normalizeProviderID(item.ID)
		if providerID == "" {
			providerID = slugify(item.Name)
		}
		if providerID == "" {
			providerID = fmt.Sprintf("provider-%d", index+1)
		}
		if seenProvider[providerID] {
			return RuntimeConfig{}, fmt.Errorf("duplicate provider id: %s", providerID)
		}
		seenProvider[providerID] = true

		providerCfg := RuntimeProviderConfig{
			ID:        providerID,
			Name:      fallback(strings.TrimSpace(item.Name), providerID),
			Protocol:  fallback(strings.TrimSpace(item.Protocol), ProtocolOpenAICompatible),
			BaseURL:   strings.TrimSpace(item.BaseURL),
			APIKey:    strings.TrimSpace(item.APIKey),
			Headers:   normalizeHeaders(item.Headers),
			Enabled:   item.Enabled,
			Models:    normalizeModelVariants(item.Models),
			TrialKeys: normalizeRuntimeKeys(item.TrialKeys),
			PaidKeys:  normalizeRuntimeKeys(item.PaidKeys),
		}
		if providerCfg.Enabled && firstEnabledProvider == "" {
			firstEnabledProvider = providerCfg.ID
		}
		normalized.Providers = append(normalized.Providers, providerCfg)
	}

	if normalized.DefaultProvider == "" {
		normalized.DefaultProvider = firstEnabledProvider
	}
	if normalized.DefaultProvider == "" && len(normalized.Providers) > 0 {
		normalized.DefaultProvider = normalized.Providers[0].ID
	}
	if normalized.DefaultProvider != "" {
		found := false
		for index := range normalized.Providers {
			if normalized.Providers[index].ID == normalized.DefaultProvider {
				found = true
				if !normalized.Providers[index].Enabled {
					normalized.Providers[index].Enabled = true
					if firstEnabledProvider == "" {
						firstEnabledProvider = normalized.DefaultProvider
					}
				}
				break
			}
		}
		if !found {
			return RuntimeConfig{}, fmt.Errorf("default provider not found: %s", normalized.DefaultProvider)
		}
	}
	if !normalized.Enabled && len(normalized.Providers) > 0 {
		for _, item := range normalized.Providers {
			if item.Enabled {
				normalized.Enabled = true
				break
			}
		}
	}
	return normalized, nil
}

func (cfg RuntimeConfig) DeepCopy() RuntimeConfig {
	copyCfg := RuntimeConfig{
		Enabled:         cfg.Enabled,
		DefaultProvider: cfg.DefaultProvider,
		CooldownSeconds: cfg.CooldownSeconds,
		ProbeLimit:      cfg.ProbeLimit,
		Providers:       make([]RuntimeProviderConfig, 0, len(cfg.Providers)),
	}
	for _, provider := range cfg.Providers {
		copyCfg.Providers = append(copyCfg.Providers, RuntimeProviderConfig{
			ID:        provider.ID,
			Name:      provider.Name,
			Protocol:  provider.Protocol,
			BaseURL:   provider.BaseURL,
			APIKey:    provider.APIKey,
			Headers:   normalizeHeaders(provider.Headers),
			Enabled:   provider.Enabled,
			Models:    append([]ModelVariant{}, provider.Models...),
			TrialKeys: append([]RuntimeKeyConfig{}, provider.TrialKeys...),
			PaidKeys:  append([]RuntimeKeyConfig{}, provider.PaidKeys...),
		})
	}
	return copyCfg
}

func (cfg RuntimeConfig) ToModelCatalog() ModelCatalog {
	providers := make([]ProviderCatalog, 0, len(cfg.Providers))
	for _, item := range cfg.Providers {
		providers = append(providers, ProviderCatalog{
			Provider: item.ID,
			Variants: append([]ModelVariant{}, item.Models...),
		})
	}
	return ModelCatalog{Providers: providers}
}

func legacyRuntimeKeys(aliases []string, softConcurrency int) []RuntimeKeyConfig {
	result := make([]RuntimeKeyConfig, 0, len(aliases))
	for _, alias := range aliases {
		trimmed := strings.TrimSpace(alias)
		if trimmed == "" {
			continue
		}
		result = append(result, RuntimeKeyConfig{Alias: trimmed, APIKey: trimmed, Enabled: true, SoftConcurrencyLimit: softConcurrency})
	}
	return result
}

func normalizeRuntimeKeys(items []RuntimeKeyConfig) []RuntimeKeyConfig {
	result := make([]RuntimeKeyConfig, 0, len(items))
	for _, item := range items {
		alias := strings.TrimSpace(item.Alias)
		if alias == "" {
			continue
		}
		entry := RuntimeKeyConfig{
			Alias:                alias,
			APIKey:               strings.TrimSpace(item.APIKey),
			Enabled:              item.Enabled,
			ModelAllowlist:       normalizeStringList(item.ModelAllowlist),
			SoftConcurrencyLimit: item.SoftConcurrencyLimit,
		}
		if entry.SoftConcurrencyLimit <= 0 {
			entry.SoftConcurrencyLimit = 2
		}
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Alias < result[j].Alias })
	return result
}

func normalizeModelVariants(items []ModelVariant) []ModelVariant {
	result := make([]ModelVariant, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		alias := strings.ToLower(strings.TrimSpace(item.Alias))
		modelName := strings.TrimSpace(item.ModelName)
		if alias == "" || modelName == "" {
			continue
		}
		if seen[alias] {
			continue
		}
		seen[alias] = true
		result = append(result, ModelVariant{
			Alias:      alias,
			ModelName:  modelName,
			UseCase:    strings.TrimSpace(item.UseCase),
			QueueTiers: normalizeStringList(item.QueueTiers),
			FallbackTo: strings.TrimSpace(item.FallbackTo),
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Alias < result[j].Alias })
	return result
}

func normalizeHeaders(headers map[string]string) map[string]string {
	if len(headers) == 0 {
		return map[string]string{}
	}
	result := make(map[string]string, len(headers))
	for key, value := range headers {
		trimmedKey := strings.TrimSpace(key)
		trimmedValue := strings.TrimSpace(value)
		if trimmedKey == "" || trimmedValue == "" {
			continue
		}
		result[trimmedKey] = trimmedValue
	}
	return result
}

func normalizeProviderID(raw string) string {
	return slugify(raw)
}

func normalizeStringList(items []string) []string {
	result := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		result = append(result, trimmed)
	}
	return result
}

func slugify(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return ""
	}
	var builder strings.Builder
	lastDash := false
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastDash = false
		case char == '-', char == '_', char == ' ', char == '.', char == '/':
			if !lastDash && builder.Len() > 0 {
				builder.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}
