package docgen

import (
	"contextree/internal/application/analyze"
	"contextree/internal/domain"
	"contextree/internal/ports/output"
)

type DocGen struct {
	renderer         output.Renderer
	analysisRenderer output.AnalysisRenderer
}

func NewDocGen(renderer output.Renderer, analysisRenderer output.AnalysisRenderer) *DocGen {
	return &DocGen{
		renderer:         renderer,
		analysisRenderer: analysisRenderer,
	}
}

func (d *DocGen) Execute(
	tree domain.Tree,
	analysis analyze.AnalysisResult,
) string {

	var out string

	out += d.renderer.Render(tree)

	out += d.analysisRenderer.Render(analysis)

	return out
}
