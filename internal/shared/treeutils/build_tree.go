package treeutils

import "contextree/internal/domain"

func BuildTree(node domain.Node, prefix string, isLast bool, out *string) {
	connector := "├── "
	if isLast {
		connector = "└── "
	}

	if prefix == "" {
		*out += node.Name + "\n"
	} else {
		*out += prefix + connector + node.Name + "\n"
	}

	newPrefix := prefix
	if isLast {
		newPrefix += "    "
	} else {
		newPrefix += "│   "
	}

	for i, child := range node.Children {
		last := i == len(node.Children)-1
		BuildTree(child, newPrefix, last, out)
	}
}
