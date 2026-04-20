package ai

import (
	"contextree/internal/application/config"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	envAIProvider       = "CONTEXTREE_AI_PROVIDER"
	envAIModel          = "CONTEXTREE_AI_MODEL"
	envOpenAIAPIKey     = "OPENAI_API_KEY"
	envGeminiAPIKey     = "GEMINI_API_KEY"
	envGroqAPIKey       = "GROQ_API_KEY"
	envAIFallbackToMock = "CONTEXTREE_AI_FALLBACK_MOCK"
	envAIFallbackChain  = "CONTEXTREE_AI_FALLBACK_CHAIN"
)

func NewProviderFromConfig(cfg config.Config, strict bool) (AIProvider, ProviderResolution, error) {
	providerName := strings.ToLower(strings.TrimSpace(os.Getenv(envAIProvider)))
	if providerName == "" {
		providerName = strings.ToLower(strings.TrimSpace(cfg.AI.Provider))
	}
	if providerName == "" {
		providerName = "gemini"
	}
	if providerName == "grog" {
		providerName = "groq"
	}

	explicitModel := strings.TrimSpace(os.Getenv(envAIModel))

	fallback := cfg.AI.FallbackToMock
	if raw := strings.TrimSpace(os.Getenv(envAIFallbackToMock)); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			fallback = parsed
		}
	}
	if strict {
		fallback = false
	}

	fallbackChain := buildFallbackChain(cfg)
	providerOrder := buildProviderOrder(providerName, fallbackChain, fallback)
	if strict {
		providerOrder = removeMockProvider(providerOrder)
	}
	if len(providerOrder) == 0 {
		if strict {
			return nil, ProviderResolution{}, fmt.Errorf("--ai-strict no permite provider mock como unica opcion")
		}
		return nil, ProviderResolution{}, fmt.Errorf("no hay providers AI configurados")
	}

	var available []namedProvider
	var errorsByProvider []string

	for i, name := range providerOrder {
		selectedModel := resolveModelForProvider(name, cfg, explicitModel, i == 0)

		provider, err := instantiateProvider(name, selectedModel, cfg)
		if err != nil {
			errorsByProvider = append(errorsByProvider, fmt.Sprintf("%s: %v", name, err))
			continue
		}

		available = append(available, namedProvider{name: name, provider: provider})
	}

	if len(available) == 0 {
		if len(errorsByProvider) > 0 {
			return nil, ProviderResolution{}, fmt.Errorf("no hay providers AI disponibles: %s", strings.Join(errorsByProvider, " | "))
		}
		return nil, ProviderResolution{}, fmt.Errorf("no hay providers AI disponibles")
	}

	if len(available) == 1 {
		name := available[0].name
		return available[0].provider, ProviderResolution{Provider: name, IsMock: name == "mock"}, nil
	}

	chainNames := make([]string, 0, len(available))
	for _, item := range available {
		chainNames = append(chainNames, item.name)
	}

	return NewChainedProvider(available), ProviderResolution{Provider: strings.Join(chainNames, " -> "), IsMock: chainNames[0] == "mock"}, nil

}

func buildFallbackChain(cfg config.Config) []string {
	if raw := strings.TrimSpace(os.Getenv(envAIFallbackChain)); raw != "" {
		return splitAndNormalizeProviders(raw)
	}

	out := make([]string, 0, len(cfg.AI.FallbackChain))
	for _, name := range cfg.AI.FallbackChain {
		normalized := normalizeProviderName(name)
		if normalized != "" {
			out = append(out, normalized)
		}
	}

	return out
}

func buildProviderOrder(primary string, fallbackChain []string, fallbackToMock bool) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 1+len(fallbackChain)+1)

	appendProvider := func(name string) {
		name = normalizeProviderName(name)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}

	appendProvider(primary)
	for _, p := range fallbackChain {
		appendProvider(p)
	}
	if fallbackToMock {
		appendProvider("mock")
	}

	return out
}

func removeMockProvider(providers []string) []string {
	out := make([]string, 0, len(providers))
	for _, p := range providers {
		if normalizeProviderName(p) == "mock" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func splitAndNormalizeProviders(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		normalized := normalizeProviderName(p)
		if normalized == "" {
			continue
		}
		out = append(out, normalized)
	}
	return out
}

func normalizeProviderName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "grog" {
		return "groq"
	}
	return name
}

func instantiateProvider(providerName, model string, cfg config.Config) (AIProvider, error) {
	providerName = normalizeProviderName(providerName)
	apiKeyEnv, apiKey := resolveAPIKeyForProvider(providerName, cfg)

	switch providerName {
	case "mock":
		return NewMockProvider(), nil
	case "openai":
		provider := NewOpenAIProvider(apiKey, model, cfg.AI.BaseURL)
		if apiKey == "" {
			return nil, fmt.Errorf("provider openai requiere API key en variable %s", apiKeyEnv)
		}
		return provider, nil
	case "gemini":
		provider := NewGeminiProvider(apiKey, model, cfg.AI.BaseURL)
		if apiKey == "" {
			return nil, fmt.Errorf("provider gemini requiere API key en variable %s", apiKeyEnv)
		}
		return provider, nil
	case "groq":
		provider := NewGroqProvider(apiKey, model, cfg.AI.BaseURL)
		if apiKey == "" {
			return nil, fmt.Errorf("provider groq requiere API key en variable %s", apiKeyEnv)
		}
		return provider, nil
	default:
		return nil, fmt.Errorf("provider AI no soportado: %q", providerName)
	}
}

func resolveAPIKeyForProvider(providerName string, cfg config.Config) (string, string) {
	defaultEnv := defaultAPIKeyEnv(providerName)

	providerName = normalizeProviderName(providerName)
	configuredProvider := normalizeProviderName(cfg.AI.Provider)
	configuredEnv := strings.TrimSpace(cfg.AI.APIKeyEnv)
	canUseConfiguredEnv := configuredEnv != "" && (configuredProvider == "" || configuredProvider == providerName)
	if canUseConfiguredEnv {
		if key := strings.TrimSpace(os.Getenv(configuredEnv)); key != "" {
			return configuredEnv, key
		}
	}

	return defaultEnv, strings.TrimSpace(os.Getenv(defaultEnv))
}

func defaultAPIKeyEnv(providerName string) string {
	switch normalizeProviderName(providerName) {
	case "openai":
		return envOpenAIAPIKey
	case "groq":
		return envGroqAPIKey
	case "gemini":
		return envGeminiAPIKey
	default:
		return envGeminiAPIKey
	}
}

func resolveModelForProvider(providerName string, cfg config.Config, envModel string, isPrimary bool) string {
	envModel = strings.TrimSpace(envModel)
	if envModel != "" {
		return envModel
	}

	if !isPrimary {
		return ""
	}

	configuredProvider := normalizeProviderName(cfg.AI.Provider)
	providerName = normalizeProviderName(providerName)
	configuredModel := strings.TrimSpace(cfg.AI.Model)

	if configuredModel == "" {
		return ""
	}

	if configuredProvider == "" || configuredProvider == providerName {
		return configuredModel
	}

	return ""
}
