package analyze

import (
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"os"
	"strings"
)

func detectDependencies(node domain.Node) map[string][]string {
	deps := make(map[string][]string)

	nodes := treeutils.Flatten(node)

	for _, n := range nodes {
		if !strings.HasSuffix(n.Name, ".go") {
			continue
		}

		content, _ := os.ReadFile(n.Path)

		if strings.Contains(string(content), "internal/domain") {
			deps["application"] = append(deps["application"], "domain")
		}
	}

	return deps
}
