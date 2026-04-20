package renderer

import (
	"contextree/internal/domain"
	"contextree/internal/ports/output"
	"strings"
)

type renderCLI struct{}

func NewRenderCli() output.Renderer {
	return &renderCLI{}
}

func (r *renderCLI) Render(tree domain.Tree) string {
	var out strings.Builder
	r.renderNode(tree.Root, "", true, &out)
	return out.String()
}

func (r *renderCLI) renderNode(node domain.Node, prefix string, isLast bool, out *strings.Builder) {
	connector := "├── "
	if isLast {
		connector = "└── "
	}

	name := node.Name
	if node.IsDir {
		name = FolderStyle.Render(name)
	}

	if prefix == "" {
		out.WriteString(name)
		out.WriteString("\n")
	} else {
		out.WriteString(prefix)
		out.WriteString(connector)
		out.WriteString(name)
		out.WriteString("\n")
	}

	newPrefix := prefix
	if isLast {
		newPrefix += "    "
	} else {
		newPrefix += "│   "
	}

	for i, child := range node.Children {
		last := i == len(node.Children)-1
		r.renderNode(child, newPrefix, last, out)
	}
}
