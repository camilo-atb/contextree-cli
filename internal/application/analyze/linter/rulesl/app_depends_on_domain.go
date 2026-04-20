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

type appDependsOnDomainRule struct{}

func NewAppDependsOnDomainRule() linter.Rule {
	return &appDependsOnDomainRule{}
}

func (r *appDependsOnDomainRule) Name() string {
	return "app_depends_on_domain"
}

func (r *appDependsOnDomainRule) Check(tree domain.Tree) linter.Issue {

	nodes := treeutils.Flatten(tree.Root)

	var evidence []string
	var totalAppFiles int
	var filesUsingDomain int

	for _, n := range nodes {

		if !utils.IsInLayer(n.Path, "application") || !strings.HasSuffix(n.Name, ".go") {
			continue
		}

		totalAppFiles++

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, n.Path, nil, parser.ImportsOnly)
		if err != nil {
			continue
		}

		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, "\"")
			if strings.Contains(path, "internal/domain") {
				filesUsingDomain++
				evidence = append(evidence, n.Path+" → "+path)
				break
			}
		}
	}

	if totalAppFiles == 0 {
		return linter.Issue{
			Rule:        r.Name(),
			Description: "No se encontraron archivos en application (puede ser una estructura alternativa)",
			Severity:    "info",
			Passed:      true,
		}
	}

	if filesUsingDomain == 0 {
		hasPorts := false
		for _, n := range nodes {
			if strings.Contains(strings.ToLower(n.Path), "ports") {
				hasPorts = true
				break
			}
		}

		if hasPorts {
			return linter.Issue{
				Rule:        r.Name(),
				Description: "Application sin import directo a Domain (valido en estilos orientados a puertos)",
				Severity:    "info",
				Passed:      true,
			}
		}

		return linter.Issue{
			Rule:        r.Name(),
			Description: "Application no usa Domain en ningun punto (revisar si coincide con el estilo esperado)",
			Severity:    "warning",
			Passed:      false,
		}
	}

	ratio := float64(filesUsingDomain) / float64(totalAppFiles)

	if ratio < 0.3 {
		return linter.Issue{
			Rule:        r.Name(),
			Description: "Poca interaccion entre Application y Domain (validar si es intencional)",
			Severity:    "warning",
			Passed:      false,
			Evidence:    evidence,
		}
	}

	return linter.Issue{
		Rule:        r.Name(),
		Description: "Application usa Domain correctamente",
		Severity:    "info",
		Passed:      true,
		Evidence:    evidence,
	}
}
