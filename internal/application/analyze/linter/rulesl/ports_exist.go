package rulesl

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"strings"
)

type portsExistRule struct{}

func NewPortsExistRule() linter.Rule {
	return &portsExistRule{}
}

func (r *portsExistRule) Name() string {
	return "ports_exist"
}

func (r *portsExistRule) Check(tree domain.Tree) linter.Issue {

	nodes := treeutils.Flatten(tree.Root)

	found := false
	foundAdapters := false

	for _, n := range nodes {
		lp := strings.ToLower(n.Path)
		if strings.Contains(lp, "ports") || strings.Contains(lp, "contracts") || strings.Contains(lp, "boundaries") {
			found = true
			break
		}
		if strings.Contains(lp, "adapter") {
			foundAdapters = true
		}
	}

	if !found {
		if foundAdapters {
			return linter.Issue{
				Rule:        r.Name(),
				Description: "Se detectan adapters sin puertos explicitos (revisar si la inversion de dependencias esta clara)",
				Severity:    "warning",
				Passed:      false,
			}
		}

		return linter.Issue{
			Rule:        r.Name(),
			Description: "No se detectan puertos explicitos (puede ser valido en otros estilos)",
			Severity:    "info",
			Passed:      true,
		}
	}

	return linter.Issue{
		Rule:        r.Name(),
		Description: "Se detectan puertos (correcto)",
		Severity:    "info",
		Passed:      true,
	}
}
