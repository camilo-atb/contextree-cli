package rulesl

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"contextree/internal/shared/astutils"
	"contextree/internal/shared/treeutils"
	"contextree/internal/shared/utils"
	"strings"
)

type mixedResponsibilityRule struct{}

func NewMixedResponsibilityRule() linter.Rule {
	return &mixedResponsibilityRule{}
}

func (r *mixedResponsibilityRule) Name() string {
	return "mixed_responsibility"
}

func (r *mixedResponsibilityRule) Check(tree domain.Tree) linter.Issue {

	nodes := treeutils.Flatten(tree.Root)

	var errors []string
	var warnings []string

	for _, n := range nodes {

		if !strings.HasSuffix(n.Name, ".go") {
			continue
		}

		imports, err := astutils.GetImports(n.Path)
		if err != nil {
			continue
		}

		if utils.IsInLayer(n.Path, "application") {

			for _, imp := range imports {

				if utils.IsInLayer(imp, "adapters") {
					errors = append(errors, n.Path+" → "+imp)
				}

				if (imp == "os" || strings.HasPrefix(imp, "os/")) && !isAnalyzer(n.Path) {
					warnings = append(warnings, n.Path+" → "+imp)
				}
			}
		}

		if utils.IsInLayer(n.Path, "domain") {

			for _, imp := range imports {

				if imp == "os" || strings.HasPrefix(imp, "os/") ||
					utils.IsInLayer(imp, "adapters") {

					errors = append(errors, n.Path+" → "+imp)
				}
			}
		}
	}

	if len(errors) > 0 {
		return linter.Issue{
			Rule:        r.Name(),
			Description: "Mezcla de responsabilidades (violación de capas)",
			Severity:    "error",
			Passed:      false,
			Evidence:    errors,
		}
	}

	if len(warnings) > 0 {
		return linter.Issue{
			Rule:        r.Name(),
			Description: "Posible mezcla de responsabilidades",
			Severity:    "warning",
			Passed:      false,
			Evidence:    warnings,
		}
	}

	return linter.Issue{
		Rule:        r.Name(),
		Description: "Responsabilidades bien separadas",
		Severity:    "info",
		Passed:      true,
	}
}

func isAnalyzer(path string) bool {
	return strings.Contains(path, "analyze") ||
		strings.Contains(path, "scan") ||
		strings.Contains(path, "parser")
}
