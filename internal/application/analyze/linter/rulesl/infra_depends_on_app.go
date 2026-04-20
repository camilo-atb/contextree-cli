package rulesl

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"contextree/internal/shared/utils"
	"go/parser"
	"go/token"
	"strings"
)

type infraDependsOnAppRule struct{}

func NewInfraDependsOnAppRule() linter.Rule {
	return &infraDependsOnAppRule{}
}

func (r *infraDependsOnAppRule) Name() string {
	return "infra_depends_on_app"
}

func (r *infraDependsOnAppRule) Check(tree domain.Tree) linter.Issue {

	nodes := treeutils.Flatten(tree.Root)
	var evidence []string

	for _, n := range nodes {

		if !strings.Contains(n.Path, "adapters") || !strings.HasSuffix(n.Name, ".go") {
			continue
		}

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, n.Path, nil, parser.ImportsOnly)
		if err != nil {
			continue
		}

		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, "\"")

			if utils.IsInLayer(path, "application") {
				evidence = append(evidence, n.Path+" → "+path)
			}
		}
	}

	if len(evidence) == 0 {
		hasInfrastructure := false
		for _, n := range nodes {
			lp := strings.ToLower(n.Path)
			if strings.Contains(lp, "adapter") || strings.Contains(lp, "infrastructure") {
				hasInfrastructure = true
				break
			}
		}

		if !hasInfrastructure {
			return linter.Issue{
				Rule:        r.Name(),
				Description: "No se detecta infraestructura explicita para evaluar dependencia",
				Severity:    "info",
				Passed:      true,
			}
		}

		return linter.Issue{
			Rule:        r.Name(),
			Description: "No hay dependencia directa de Infrastructure hacia Application (puede ser valido segun el estilo)",
			Severity:    "info",
			Passed:      true,
		}
	}

	return linter.Issue{
		Rule:        r.Name(),
		Description: "Infrastructure depende de Application (correcto)",
		Severity:    "info",
		Passed:      true,
		Evidence:    evidence,
	}
}
