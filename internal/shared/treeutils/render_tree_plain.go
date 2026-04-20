package treeutils

import "contextree/internal/domain"

func RenderTreePlain(tree domain.Tree) string {
	var out string
	BuildTree(tree.Root, "", true, &out)
	return out
}
