package linter

import (
	"contextree/internal/application/analyze/profile"
	"contextree/internal/domain"
	"path/filepath"
	"strings"
)

type engine struct {
	rules []Rule
}

func NewEngine(rules []Rule) *engine {
	return &engine{rules: rules}
}

func (e *engine) Run(tree domain.Tree, p profile.ResolvedProfile) []Issue {
	var issues []Issue

	for _, r := range e.rules {
		ruleName := strings.ToLower(strings.TrimSpace(r.Name()))

		rulePolicy, hasRulePolicy := p.Rules[ruleName]
		if hasRulePolicy && !rulePolicy.Enabled {
			continue
		}

		result := r.Check(tree)

		if hasRulePolicy && rulePolicy.Severity != "" && !result.Passed {
			result.Severity = rulePolicy.Severity
		}

		relaxed := p.Relaxed || (hasRulePolicy && rulePolicy.Relaxed)
		if relaxed && !result.Passed {
			result.Severity = relaxSeverity(result.Severity)
		}

		exclude := append([]string{}, p.Exclude...)
		if hasRulePolicy && len(rulePolicy.Exclude) > 0 {
			exclude = append(exclude, rulePolicy.Exclude...)
		}
		if len(exclude) > 0 && len(result.Evidence) > 0 {
			result.Evidence = filterEvidenceByExclude(result.Evidence, exclude)
		}

		if hasRulePolicy && len(rulePolicy.Options) > 0 {
			result = applyRuleOptions(ruleName, result, rulePolicy.Options)
		}

		if result.Severity != "" {
			issues = append(issues, result)
		}
	}

	return issues
}

func relaxSeverity(sev string) string {
	switch strings.ToLower(strings.TrimSpace(sev)) {
	case "error":
		return "warning"
	case "warning":
		return "info"
	default:
		return sev
	}
}

func filterEvidenceByExclude(evidence []string, exclude []string) []string {
	if len(evidence) == 0 || len(exclude) == 0 {
		return evidence
	}

	var out []string
	for _, ev := range evidence {
		if !matchesAnyExclude(ev, exclude) {
			out = append(out, ev)
		}
	}

	return out
}

func matchesAnyExclude(value string, patterns []string) bool {
	normalized := strings.ToLower(filepath.ToSlash(value))

	for _, p := range patterns {
		pat := strings.ToLower(strings.TrimSpace(filepath.ToSlash(p)))
		if pat == "" {
			continue
		}

		if strings.Contains(normalized, pat) {
			return true
		}

		if ok, _ := filepath.Match(pat, normalized); ok {
			return true
		}
	}

	return false
}

func applyRuleOptions(ruleName string, issue Issue, options map[string]any) Issue {
	if len(options) == 0 {
		return issue
	}

	allowAnalyzerOS := boolOption(options, "allow_analyzer_os")

	if ruleName == "mixed_responsibility" && allowAnalyzerOS && len(issue.Evidence) > 0 {
		filtered := make([]string, 0, len(issue.Evidence))
		for _, ev := range issue.Evidence {
			low := strings.ToLower(ev)
			if strings.Contains(low, " → os") || strings.Contains(low, " -> os") || strings.Contains(low, "→ os/") || strings.Contains(low, "-> os/") {
				continue
			}
			filtered = append(filtered, ev)
		}
		issue.Evidence = filtered
	}

	return issue
}

func boolOption(options map[string]any, key string) bool {
	v, ok := options[key]
	if !ok {
		return false
	}

	b, ok := v.(bool)
	if !ok {
		return false
	}

	return b
}
