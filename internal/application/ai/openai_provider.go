package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenAIProvider struct {
	apiKey string
	model  string
	url    string
	http   *http.Client
}

func NewOpenAIProvider(apiKey string, model string, baseURL string) *OpenAIProvider {
	m := strings.TrimSpace(model)
	if m == "" {
		m = "gpt-4o-mini"
	}

	u := strings.TrimSpace(baseURL)
	if u == "" {
		u = "https://api.openai.com/v1/chat/completions"
	}

	return &OpenAIProvider{
		apiKey: strings.TrimSpace(apiKey),
		model:  m,
		url:    u,
		http: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (p *OpenAIProvider) Generate(prompt string) (string, error) {
	return p.GenerateWithContext(prompt, PromptContext{})
}

func (p *OpenAIProvider) GenerateWithContext(prompt string, context PromptContext) (string, error) {
	if p.apiKey == "" {
		return "", fmt.Errorf("openai api key no configurada")
	}

	ctxPayload := ""
	if b, err := json.Marshal(context); err == nil {
		ctxPayload = string(b)
	}

	system := "Eres un arquitecto de software senior. Redacta documentacion tecnica corporativa, accionable y sin repetir literalmente score/issues/capas."
	userPrompt := prompt
	if ctxPayload != "" {
		userPrompt += "\n\nContexto estructurado:\n" + ctxPayload
	}

	reqBody := map[string]any{
		"model": p.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0.2,
	}

	data, _ := json.Marshal(reqBody)
	req, err := http.NewRequest(http.MethodPost, p.url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("openai request fallida (%d): %s", resp.StatusCode, string(body))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("openai no devolvio contenido")
	}

	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
