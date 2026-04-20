package renderer

import (
	"contextree/internal/application/analyze"
	"contextree/internal/ports/output"
)

type renderAnalysisMarkdown struct{}

func NewAnalysisMarkdown() output.AnalysisRenderer {
	return &renderAnalysisMarkdown{}
}

func (r *renderAnalysisMarkdown) Render(result analyze.AnalysisResult) string {
	var out string

	out += "## Arquitectura detectada\n\n"
	out += "Tipo: " + result.Type + "\n\n"

	out += "### Capas\n\n"

	for _, l := range result.Layers {
		out += "- " + l.Name + "\n"
		out += "  → " + l.Description + "\n\n"
	}

	out += "### Diagrama\n\n"
	out += analyze.GenerateMermaid(result)

	out += "## 📊 Evaluación\n\n"
	out += "```\n" + result.Summary + "\n```\n"

	return out
}
