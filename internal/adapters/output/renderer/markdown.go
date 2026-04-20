package renderer

import (
	"contextree/internal/domain"
	"contextree/internal/ports/output"
	"fmt"
	"strings"
)

type markdown struct{}

func NewMarckdown() output.Renderer {
	return &markdown{}
}

func (m *markdown) Render(tree domain.Tree) string {
	var builder strings.Builder

	builder.WriteString("# 📂 Estructura del Proyecto\n\n")

	builder.WriteString("```text\n")
	m.renderNode(tree.Root, 0, "", &builder)
	builder.WriteString("```\n\n")

	return builder.String()
}

func (m *markdown) renderNode(node domain.Node, level int, prefix string, b *strings.Builder) {
	if level == 0 {
		b.WriteString(fmt.Sprintf("%s/\n", node.Name))
	} else {
		b.WriteString(fmt.Sprintf("%s%s\n", prefix, node.Name))
	}

	numChildren := len(node.Children)
	for i, child := range node.Children {
		isLast := i == numChildren-1

		connector := "├── "
		if isLast {
			connector = "└── "
		}

		nextPrefix := strings.Replace(prefix, "├── ", "│   ", 1)
		nextPrefix = strings.Replace(nextPrefix, "└── ", "    ", 1)

		if level > 0 {
			nextPrefix = nextPrefix + connector
		} else {
			nextPrefix = connector
		}

		m.renderNode(child, level+1, nextPrefix, b)
	}
}
