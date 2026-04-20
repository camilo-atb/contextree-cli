package cli

import (
	docxadapter "contextree/internal/adapters/output/docx"
	"contextree/internal/adapters/output/renderer"
	"contextree/internal/application/ai"
	"contextree/internal/application/analyze"
	"contextree/internal/application/analyze/profile"
	appdocgen "contextree/internal/application/docgen"
	"contextree/internal/domain"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var aiMode string
var aiReadmeOut string
var aiDocxOut string
var aiStrict bool

const mockModeWarning = "AI funcionando en modo mock. Salida no representa analisis real."

func aiBlockTitle(provider string) string {
	return "Retroalimentación IA - " + aiProviderLabel(provider)
}

func normalizeAndValidateAIMode() error {
	aiMode = strings.ToLower(strings.TrimSpace(aiMode))
	if !ai.IsValidMode(aiMode) {
		return fmt.Errorf("valor invalido para --ai: %q (use off, explain o full)", aiMode)
	}

	if aiMode == string(ai.ModeOff) {
		aiMode = ""
	}

	return nil
}

func enrichWithAI(projectPath string, tree domain.Tree, result analyze.AnalysisResult, resolvedProfile profile.ResolvedProfile, purpose ai.Purpose) (ai.EnrichOutput, ai.ProviderResolution, ai.AIProvider, error) {
	return enrichWithAIWithTemplate(projectPath, tree, result, resolvedProfile, purpose, nil)
}

func enrichWithAIWithTemplate(projectPath string, tree domain.Tree, result analyze.AnalysisResult, resolvedProfile profile.ResolvedProfile, purpose ai.Purpose, templateHeadings []string) (ai.EnrichOutput, ai.ProviderResolution, ai.AIProvider, error) {
	cfg, err := loadConfigForProfiles()
	if err != nil {
		return ai.EnrichOutput{}, ai.ProviderResolution{}, nil, err
	}

	provider, resolution, err := ai.NewProviderFromConfig(cfg, aiStrict)
	if err != nil {
		return ai.EnrichOutput{}, ai.ProviderResolution{}, nil, err
	}

	mode := ai.ModeExplain
	if purpose == ai.PurposeDocumentation {
		mode = ai.ModeDoc
	}
	enricher := ai.NewEnricher(provider)
	out, err := enricher.Enrich(ai.EnrichRequest{
		ProjectPath:      projectPath,
		Tree:             tree,
		Result:           result,
		Profile:          resolvedProfile,
		TemplateHeadings: templateHeadings,
		Mode:             mode,
		Purpose:          purpose,
	})
	if err != nil {
		return ai.EnrichOutput{}, ai.ProviderResolution{}, provider, err
	}

	resolution = resolveEffectiveProviderResolution(provider, resolution)
	logAIProvider(resolution)

	return out, resolution, provider, nil
}

func renderAnalyzeWithAI(base string, enrichment ai.EnrichOutput, resolution ai.ProviderResolution) string {
	if aiMode == "" {
		return base
	}

	warning := ""
	if resolution.IsMock {
		warning = mockModeWarning
	}

	if output == "json" {
		payload := map[string]any{
			"analysis": json.RawMessage(base),
			"ai":       enrichment,
		}
		if warning != "" {
			payload["ai_warning"] = warning
		}
		data, _ := json.Marshal(payload)
		if pretty {
			data, _ = json.MarshalIndent(payload, "", "  ")
		}
		return string(data)
	}

	var out strings.Builder
	out.WriteString(base)
	out.WriteString("\n\n")
	if strings.TrimSpace(outFile) == "" {
		out.WriteString(renderer.TitleStyle.Render(aiBlockTitle(resolution.Provider)))
	} else {
		out.WriteString(aiBlockTitle(resolution.Provider))
	}
	out.WriteString("\n\n")
	if warning != "" {
		if output == "cli" && strings.TrimSpace(outFile) == "" {
			out.WriteString(renderer.WarnStyle.Render("Warning"))
			out.WriteString("\n\n")
		} else {
			out.WriteString("## Warning\n\n")
		}
		out.WriteString(warning)
		out.WriteString("\n\n")
	}

	r := renderer.NewRenderAIMarkdown()
	if enrichment.Explanation != "" {
		out.WriteString(r.RenderExplain(enrichment))
		out.WriteString("\n")
	}
	if enrichment.Documentation != "" {
		out.WriteString("\n")
		out.WriteString(r.RenderDoc(enrichment))
		out.WriteString("\n")
	}

	return out.String()
}

func aiProviderLabel(raw string) string {
	provider := strings.TrimSpace(raw)
	if provider == "" {
		return "Unknown"
	}

	lower := strings.ToLower(provider)
	switch {
	case strings.Contains(lower, "gemini"):
		return "Gemini"
	case strings.Contains(lower, "groq"):
		return "Groq"
	case strings.Contains(lower, "openai"):
		return "OpenAI"
	case strings.Contains(lower, "mock"):
		return "Mock"
	default:
		return provider
	}
}

func writeAIDocArtifactsWithTemplate(projectPath string, enrichment ai.EnrichOutput, templateHeadings []appdocgen.TemplateHeading, title string) error {
	if enrichment.Documentation == "" {
		return nil
	}

	markdownContent := "## " + title + "\n\n" + enrichment.Documentation

	mdPath := strings.TrimSpace(aiReadmeOut)
	if mdPath == "" {
		mdPath = filepath.Join(projectPath, "README.ai.md")
	}

	if err := os.WriteFile(mdPath, []byte(markdownContent), 0644); err != nil {
		return fmt.Errorf("no se pudo escribir documento AI markdown %q: %w", mdPath, err)
	}

	if strings.TrimSpace(templatePath) != "" {
		docxPath := strings.TrimSpace(templateDocxOut)
		if docxPath == "" {
			docxPath = strings.TrimSpace(aiDocxOut)
		}
		if docxPath == "" {
			docxPath = filepath.Join(projectPath, "architecture.template.ai.docx")
		}

		sections := appdocgen.ExtractTemplateSections(enrichment.Documentation, templateHeadings)
		if len(sections) == 0 {
			return fmt.Errorf("no se pudieron extraer secciones de la documentacion generada para la plantilla")
		}

		if err := docxadapter.WriteFromTemplate(templatePath, docxPath, sections, title); err != nil {
			return fmt.Errorf("no se pudo escribir documento docx con plantilla %q: %w", docxPath, err)
		}
		return nil
	}

	docxPath := strings.TrimSpace(aiDocxOut)
	if docxPath == "" {
		docxPath = filepath.Join(projectPath, "architecture.ai.docx")
	}

	docxRenderer := renderer.NewRenderAIDocx()
	if err := docxRenderer.Write(docxPath, markdownContent); err != nil {
		return fmt.Errorf("no se pudo escribir documento AI docx %q: %w", docxPath, err)
	}

	return nil
}

func logAIProvider(resolution ai.ProviderResolution) {
	provider := strings.TrimSpace(resolution.Provider)
	if provider == "" {
		provider = "unknown"
	}

	mode := "real"
	if resolution.IsMock {
		mode = "fallback"
	}

	fmt.Printf("Using AI provider: %s (%s)\n", provider, mode)
}

func resolveEffectiveProviderResolution(provider ai.AIProvider, resolution ai.ProviderResolution) ai.ProviderResolution {
	reporter, ok := provider.(ai.ProviderUsageReporter)
	if !ok {
		return resolution
	}

	used := strings.TrimSpace(reporter.LastProviderName())
	if used == "" {
		return resolution
	}

	if strings.Contains(resolution.Provider, "->") {
		resolution.Provider = fmt.Sprintf("%s (from %s)", used, resolution.Provider)
	} else {
		resolution.Provider = used
	}
	resolution.IsMock = strings.EqualFold(used, "mock")

	return resolution
}
