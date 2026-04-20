package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewGeminiProvider(apiKey string, model string, baseURL string) *GeminiProvider {
	m := strings.TrimSpace(model)
	if m == "" {
		m = "gemini-2.5-flash-lite"
	}

	return &GeminiProvider{
		apiKey:  strings.TrimSpace(apiKey),
		model:   m,
		baseURL: strings.TrimSpace(baseURL),
	}
}

func (p *GeminiProvider) Generate(prompt string) (string, error) {
	return p.GenerateWithContext(prompt, PromptContext{})
}

func (p *GeminiProvider) GenerateWithContext(prompt string, ctx PromptContext) (string, error) {
	if p.apiKey == "" {
		return "", fmt.Errorf("gemini api key no configurada")
	}

	clientCfg := &genai.ClientConfig{
		APIKey:  p.apiKey,
		Backend: genai.BackendGeminiAPI,
	}

	if p.baseURL != "" {
		clientCfg.HTTPOptions.BaseURL = p.baseURL
	}

	client, err := genai.NewClient(context.Background(), clientCfg)
	if err != nil {
		return "", fmt.Errorf("no se pudo crear cliente gemini: %w", err)
	}

	ctxPayload := ""
	if b, err := json.Marshal(ctx); err == nil {
		ctxPayload = string(b)
	}

	fullPrompt := strings.TrimSpace(prompt)
	if ctxPayload != "" {
		fullPrompt += "\n\nContexto estructurado:\n" + ctxPayload
	}

	temperature := float32(0.2)
	resp, err := client.Models.GenerateContent(
		context.Background(),
		p.model,
		genai.Text(fullPrompt),
		&genai.GenerateContentConfig{
			Temperature: &temperature,
		},
	)
	if err != nil {
		return "", fmt.Errorf("gemini request fallida: %w", err)
	}

	text := strings.TrimSpace(resp.Text())
	if text == "" {
		return "", fmt.Errorf("gemini no devolvio contenido")
	}

	return text, nil
}
