package treeutils

import "contextree/internal/domain"

func Flatten(node domain.Node) []domain.Node {
	var nodes []domain.Node

	nodes = append(nodes, node)

	for _, child := range node.Children {
		nodes = append(nodes, Flatten(child)...)
	}

	return nodes
}
