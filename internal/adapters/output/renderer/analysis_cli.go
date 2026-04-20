package renderer

import (
	"contextree/internal/application/analyze"
	"path/filepath"
	"strconv"
	"strings"
)

type renderAnalysisCLI struct{}

func NewRenderAnalysisCLI() *renderAnalysisCLI {
	return &renderAnalysisCLI{}
}

func (r *renderAnalysisCLI) Render(result analyze.AnalysisResult) string {
	var out string

	out += TitleStyle.Render("Arquitectura detectada") + "\n\n"

	out += "Tipo: " + result.Type + "\n\n"
	out += "Perfil: " + result.Profile + "\n\n"

	if len(result.Candidates) > 0 {
		out += TitleStyle.Render("Candidatos detectados:") + "\n"
		for _, c := range result.Candidates {
			out += "  - " + c.Name + " [" + c.Confidence + ", " + intToString(c.Score) + "/10]\n"
		}
		out += "\n"
	}

	out += TitleStyle.Render("Capas:") + "\n\n"

	for _, l := range result.Layers {
		out += "• " + l.Name + " (" + l.Type + ")\n"
		out += "  → " + l.Description + "\n"
		out += "  📁 " + compactPath(l.Path) + "\n\n"
	}

	out += "\n"

	out += renderSummary(result)

	out += "\n" + TitleStyle.Render("Diagrama:") + "\n\n"
	out += buildDiagram(result)

	return out
}

func buildDiagram(result analyze.AnalysisResult) string {
	var out string

	hasDomain := false
	hasApp := false
	hasInfra := false

	for _, l := range result.Layers {
		switch l.Type {
		case "domain":
			hasDomain = true
		case "application":
			hasApp = true
		case "infrastructure":
			hasInfra = true
		}
	}

	if hasDomain {
		out += "[ domain ]\n"
	}

	if hasDomain && hasApp {
		out += "    │\n"
		out += "    ▼\n"
	}

	if hasApp {
		out += "[ application ]\n"
	}

	if hasApp && hasInfra {
		out += "    │\n"
		out += "    ▼\n"
	}

	if hasInfra {
		out += "[ infrastructure ]\n"
	}

	return out
}

func renderSummary(result analyze.AnalysisResult) string {

	var out string

	out += TitleStyle.Render("Diagnóstico") + "\n\n"

	for _, i := range result.Issues {
		icon := "✔"
		style := SuccessStyle

		switch i.Severity {
		case "error":
			icon = "✖"
			style = ErrorStyle
		case "warning":
			icon = "!"
			style = WarnStyle
		case "info":
			style = SuccessStyle
		default:
			style = SuccessStyle
		}

		out += style.Render(icon+" "+i.Description) + "\n"

		for _, e := range i.Evidence {
			out += "  → " + compactEvidence(e) + "\n"
		}

		out += "\n"
	}

	return out
}

func compactEvidence(e string) string {
	parts := strings.Split(e, " → ")
	if len(parts) == 0 {
		return e
	}

	for i := range parts {
		parts[i] = compactPath(parts[i])
	}

	return strings.Join(parts, " → ")
}

func compactPath(p string) string {
	p = strings.TrimSpace(p)
	p = filepath.ToSlash(p)
	lp := strings.ToLower(p)

	if idx := strings.Index(lp, "/internal/"); idx >= 0 {
		return p[idx+1:]
	}

	if idx := strings.Index(lp, "/cmd/"); idx >= 0 {
		return p[idx+1:]
	}

	return p
}

func intToString(v int) string {
	return strconv.Itoa(v)
}
