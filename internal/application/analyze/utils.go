package analyze

import (
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"strings"
)

func containsAny(node domain.Node, keywords ...string) bool {
	nodes := treeutils.Flatten(node)

	for _, n := range nodes {
		name := strings.ToLower(n.Name)

		for _, k := range keywords {
			if strings.Contains(name, k) {
				return true
			}
		}
	}
	return false
}
