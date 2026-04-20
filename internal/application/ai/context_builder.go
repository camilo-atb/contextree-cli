package ai

import (
	"contextree/internal/application/analyze"
	"contextree/internal/application/analyze/linter"
	"contextree/internal/application/analyze/profile"
	"contextree/internal/domain"
	"contextree/internal/shared/astutils"
	"contextree/internal/shared/treeutils"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxTreeLines      = 120
	maxImportEdges    = 80
	maxEvidenceItems  = 8
	maxEvidencePerRow = 4
	maxFilesPerLayer  = 8
	maxRuleRows       = 12
	maxKeyFindings    = 6
)

func BuildPromptContext(projectPath string, purpose Purpose, mode Mode, result analyze.AnalysisResult, tree domain.Tree, activeProfile profile.ResolvedProfile, templateHeadings []string) PromptContext {
	ctx := PromptContext{
		ProjectPath:      projectPath,
		Mode:             string(mode),
		Purpose:          string(purpose),
		TemplateHeadings: trimStringSlice(templateHeadings, 12),
		Architecture:     result.Type,
		Profile:          result.Profile,
		IssueSummary:     map[string]int{"info": 0, "warning": 0, "error": 0},
		FilesByLayer:     map[string][]string{},
		Hints:            map[string]string{},
	}

	if purpose == PurposeDocumentation {
		ctx.SectionTitle = ""
	}

	for _, c := range result.Candidates {
		ctx.TopCandidates = append(ctx.TopCandidates, fmt.Sprintf("%s (%s)", c.Name, c.Confidence))
		if len(ctx.TopCandidates) == 3 {
			break
		}
	}

	seenLayer := map[string]bool{}
	for _, l := range result.Layers {
		if !seenLayer[l.Type] {
			ctx.LayerKinds = append(ctx.LayerKinds, l.Type)
			seenLayer[l.Type] = true
		}
	}

	if purpose != PurposeDocumentation {
		for _, i := range result.Issues {
			s := strings.ToLower(i.Severity)
			if _, ok := ctx.IssueSummary[s]; !ok {
				ctx.IssueSummary[s] = 0
			}
			ctx.IssueSummary[s]++

			if s == "warning" || s == "error" {
				ctx.KeyFindings = append(ctx.KeyFindings, i.Description)
			}

			if len(ctx.IssueEvidence) < maxEvidenceItems {
				evidence := trimSlice(i.Evidence, maxEvidencePerRow)
				classification := classifyIssue(i)
				ctx.IssueEvidence = append(ctx.IssueEvidence, IssueEvidence{
					Rule:           i.Rule,
					Type:           normalizeIssueType(i.Severity),
					Severity:       i.Severity,
					Description:    i.Description,
					Passed:         i.Passed,
					Evidence:       evidence,
					Classification: classification,
				})
				if !i.Passed && (classification == "acceptable" || classification == "acceptable_with_observation") {
					ctx.AcceptableObservations = append(ctx.AcceptableObservations, fmt.Sprintf("%s: %s", i.Rule, i.Description))
				}
			}
		}
		if len(ctx.KeyFindings) > maxKeyFindings {
			ctx.KeyFindings = ctx.KeyFindings[:maxKeyFindings]
		}
	}

	ctx.ProjectStructure = buildProjectStructure(projectPath, tree)
	ctx.ImportGraph = buildImportGraph(projectPath, tree)
	ctx.FilesByLayer = buildFilesByLayer(projectPath, tree, result)
	if purpose != PurposeDocumentation {
		ctx.ActiveRules = buildActiveRules(activeProfile)
	}

	ctx.Hints["no_repetition"] = "No repetir score, arquitectura detectada ni listas literales de issues"
	ctx.Hints["focus"] = "Interpretar evidencia y explicar implicaciones reales de arquitectura"
	ctx.Hints["false_positives"] = "Clasificar hallazgos contextuales como 'aceptable con observacion' cuando aplique"
	ctx.Hints["disagreement"] = "Puede discrepar del analizador cuando la evidencia muestre riesgo latente"
	ctx.Hints["anti_patterns"] = "Intentar detectar god services, mezcla de responsabilidades y crecimiento no modular usando tree/imports"
	ctx.Hints["source_of_truth"] = "Derivar afirmaciones desde issues y evidence del analyzer"
	ctx.Hints["audience"] = "Equipo tecnico y decision-makers"
	ctx.Hints["tone"] = "corporativo-tecnico"
	ctx.Hints["format"] = "Markdown profesional orientado a README y documento Word"
	ctx.Hints["token_budget"] = "Mantener respuesta concisa, con secciones completas y sin redundancia"
	if purpose == PurposeDocumentation {
		ctx.Hints["tone"] = "explicativo, narrativo, educativo"
		ctx.Hints["focus"] = "Explicar el sistema sin lenguaje de auditoria"
	}

	return ctx
}

func buildProjectStructure(projectPath string, tree domain.Tree) []string {
	nodes := treeutils.Flatten(tree.Root)
	rows := make([]string, 0, len(nodes))

	for _, n := range nodes {
		rel := relPath(projectPath, n.Path)
		if rel == "" {
			continue
		}
		if n.IsDir {
			rows = append(rows, rel+"/")
			continue
		}
		if strings.HasSuffix(strings.ToLower(n.Name), ".go") || strings.HasSuffix(strings.ToLower(n.Name), ".yaml") || strings.HasSuffix(strings.ToLower(n.Name), ".yml") {
			rows = append(rows, rel)
		}
	}

	sort.Strings(rows)
	return trimSlice(rows, maxTreeLines)
}

func buildImportGraph(projectPath string, tree domain.Tree) []string {
	nodes := treeutils.Flatten(tree.Root)
	edges := make([]string, 0, len(nodes))

	for _, n := range nodes {
		if n.IsDir || !strings.HasSuffix(strings.ToLower(n.Name), ".go") {
			continue
		}

		imports, err := astutils.GetImports(n.Path)
		if err != nil || len(imports) == 0 {
			continue
		}

		from := relPath(projectPath, n.Path)
		filtered := make([]string, 0, len(imports))
		for _, imp := range imports {
			if isRelevantImport(imp) {
				filtered = append(filtered, imp)
			}
		}
		if len(filtered) == 0 {
			continue
		}
		sort.Strings(filtered)
		edges = append(edges, fmt.Sprintf("%s -> %s", from, strings.Join(trimSlice(filtered, 8), ", ")))
	}

	sort.Strings(edges)
	return trimSlice(edges, maxImportEdges)
}

func isRelevantImport(imp string) bool {
	low := strings.ToLower(strings.TrimSpace(imp))
	if low == "" {
		return false
	}

	if strings.Contains(low, "internal/") || strings.Contains(low, "contextree/") {
		return true
	}

	switch low {
	case "os", "io", "io/fs", "net/http", "database/sql", "context", "encoding/json", "gopkg.in/yaml.v3":
		return true
	default:
		return false
	}
}

func buildFilesByLayer(projectPath string, tree domain.Tree, result analyze.AnalysisResult) map[string][]string {
	nodes := treeutils.Flatten(tree.Root)
	out := map[string][]string{}

	layerPaths := make([]analyze.LayerInfo, 0, len(result.Layers))
	for _, l := range result.Layers {
		layerPaths = append(layerPaths, l)
	}

	for _, n := range nodes {
		if n.IsDir || !strings.HasSuffix(strings.ToLower(n.Name), ".go") {
			continue
		}

		layer := detectFileLayer(n.Path, layerPaths)
		if layer == "" {
			continue
		}

		rel := relPath(projectPath, n.Path)
		if rel == "" {
			continue
		}

		out[layer] = append(out[layer], rel)
	}

	for k := range out {
		sort.Strings(out[k])
		out[k] = trimSlice(out[k], maxFilesPerLayer)
	}

	return out
}

func detectFileLayer(filePath string, layers []analyze.LayerInfo) string {
	normalized := filepath.ToSlash(strings.ToLower(filePath))
	best := ""
	bestLen := -1

	for _, l := range layers {
		lp := filepath.ToSlash(strings.ToLower(l.Path))
		if lp == "" {
			continue
		}
		if strings.Contains(normalized, lp) && len(lp) > bestLen {
			best = l.Type
			bestLen = len(lp)
		}
	}

	return best
}

func buildActiveRules(activeProfile profile.ResolvedProfile) []RuleContext {
	rules := make([]RuleContext, 0, len(activeProfile.Rules))
	keys := make([]string, 0, len(activeProfile.Rules))
	for name := range activeProfile.Rules {
		keys = append(keys, name)
	}
	sort.Strings(keys)

	for _, name := range keys {
		p := activeProfile.Rules[name]
		optionKeys := make([]string, 0, len(p.Options))
		for k := range p.Options {
			optionKeys = append(optionKeys, k)
		}
		sort.Strings(optionKeys)

		rules = append(rules, RuleContext{
			RuleName: name,
			Enabled:  p.Enabled,
			Severity: p.Severity,
			Relaxed:  p.Relaxed,
			Exclude:  trimSlice(p.Exclude, 6),
			Options:  trimSlice(optionKeys, 8),
		})
	}

	return trimSlice(rules, maxRuleRows)
}

func classifyIssue(i linter.Issue) string {
	if i.Passed {
		return "acceptable"
	}

	if matchesAny(i, "os.getenv", "os/getenv") && isRelatedToLayer(i, "application") {
		return "acceptable_with_observation"
	}

	if matchesAny(i, "config", "configuration", "logging", "logger", "zap", "slog", "logrus") {
		return "acceptable"
	}

	if isRelatedToLayer(i, "domain") && matchesAny(i, "database/sql", "gorm", "sqlx", "mongo", "redis", "net/http", "http.Client", "gin", "echo") {
		return "violation"
	}

	if strings.Contains(strings.ToLower(i.Description), "posible") {
		return "acceptable_with_observation"
	}

	switch strings.ToLower(i.Severity) {
	case "error":
		return "violation"
	case "warning":
		return "acceptable_with_observation"
	default:
		return "acceptable"
	}
}

func normalizeIssueType(severity string) string {
	s := strings.ToLower(strings.TrimSpace(severity))
	switch s {
	case "error", "warning", "info":
		return s
	default:
		return "info"
	}
}

func isRelatedToLayer(i linter.Issue, layer string) bool {
	needle := strings.ToLower(strings.TrimSpace(layer))
	for _, ev := range i.Evidence {
		if strings.Contains(strings.ToLower(ev), needle) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(i.Description), needle)
}

func matchesAny(i linter.Issue, needles ...string) bool {
	pool := strings.ToLower(i.Description + " " + strings.Join(i.Evidence, " "))
	for _, n := range needles {
		if strings.Contains(pool, strings.ToLower(n)) {
			return true
		}
	}
	return false
}

func relPath(projectPath string, fullPath string) string {
	pp := strings.TrimSpace(projectPath)
	fp := strings.TrimSpace(fullPath)
	if fp == "" {
		return ""
	}

	if pp == "" {
		return filepath.ToSlash(fp)
	}

	rel, err := filepath.Rel(pp, fp)
	if err != nil {
		return filepath.ToSlash(fp)
	}

	return filepath.ToSlash(rel)
}

func trimSlice[T any](in []T, max int) []T {
	if max <= 0 || len(in) <= max {
		return in
	}
	return in[:max]
}

func trimStringSlice(in []string, max int) []string {
	if max <= 0 || len(in) <= max {
		return in
	}
	return in[:max]
}
