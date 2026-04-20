package output

import (
	"contextree/internal/application/analyze"
	"contextree/internal/domain"
)

type Renderer interface {
	Render(tree domain.Tree) string
}

type AnalysisRenderer interface {
	Render(result analyze.AnalysisResult) string
}
