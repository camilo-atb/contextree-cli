package ai

import (
	"fmt"
	"strings"
)

type namedProvider struct {
	name     string
	provider AIProvider
}

type ChainedProvider struct {
	providers []namedProvider
	lastUsed  string
}

func NewChainedProvider(providers []namedProvider) *ChainedProvider {
	return &ChainedProvider{providers: providers}
}

func (p *ChainedProvider) Generate(prompt string) (string, error) {
	var errs []string

	for i, item := range p.providers {
		out, err := item.provider.Generate(prompt)
		if err == nil {
			p.lastUsed = item.name
			if i > 0 {
				fmt.Printf("AI provider fallback success: %s\n", item.name)
			}
			return out, nil
		}

		errs = append(errs, fmt.Sprintf("%s: %v", item.name, err))
		if i+1 < len(p.providers) {
			fmt.Printf("AI provider %s failed: %v. trying %s...\n", item.name, err, p.providers[i+1].name)
		}
	}

	return "", fmt.Errorf("todos los providers fallaron: %s", strings.Join(errs, " | "))
}

func (p *ChainedProvider) GenerateWithContext(prompt string, context PromptContext) (string, error) {
	var errs []string

	for i, item := range p.providers {
		var providerErr error

		if contextual, ok := item.provider.(ContextualAIProvider); ok {
			out, err := contextual.GenerateWithContext(prompt, context)
			if err == nil {
				p.lastUsed = item.name
				if i > 0 {
					fmt.Printf("AI provider fallback success: %s\n", item.name)
				}
				return out, nil
			}

			errs = append(errs, fmt.Sprintf("%s: %v", item.name, err))
			providerErr = err
		} else {
			out, err := item.provider.Generate(prompt)
			if err == nil {
				p.lastUsed = item.name
				if i > 0 {
					fmt.Printf("AI provider fallback success: %s\n", item.name)
				}
				return out, nil
			}

			errs = append(errs, fmt.Sprintf("%s: %v", item.name, err))
			providerErr = err
		}

		if i+1 < len(p.providers) {
			fmt.Printf("AI provider %s failed: %v. trying %s...\n", item.name, providerErr, p.providers[i+1].name)
		}
	}

	return "", fmt.Errorf("todos los providers fallaron: %s", strings.Join(errs, " | "))
}

func (p *ChainedProvider) LastProviderName() string {
	return strings.TrimSpace(p.lastUsed)
}
