package rulesl

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"contextree/internal/shared/utils"
	"os"
	"strings"
)

type domainIndependenceRule struct{}

func NewDomainIndependenceRule() linter.Rule {
	return &domainIndependenceRule{}
}

func (r *domainIndependenceRule) Name() string {
	return "domain_independence"
}

func (r *domainIndependenceRule) Check(tree domain.Tree) linter.Issue {

	nodes := treeutils.Flatten(tree.Root)

	var evidence []string

	for _, n := range nodes {

		if !utils.IsInLayer(n.Path, "domain") || !strings.HasSuffix(n.Name, ".go") {
			continue
		}

		content, _ := os.ReadFile(n.Path)
		code := string(content)

		if strings.Contains(code, "internal/adapters") ||
			strings.Contains(code, "internal/application") {

			evidence = append(evidence, n.Path)
		}
	}

	if len(evidence) > 0 {
		return linter.Issue{
			Rule:        r.Name(),
			Description: "El dominio depende de capas externas (violación grave)",
			Severity:    "error",
			Passed:      false,
			Evidence:    evidence,
		}
	}

	return linter.Issue{
		Rule:        r.Name(),
		Description: "Dominio independiente (correcto)",
		Severity:    "info",
		Passed:      true,
	}
}
