package renderer

import "contextree/internal/application/ai"

type renderAIMarkdown struct{}

func NewRenderAIMarkdown() *renderAIMarkdown {
	return &renderAIMarkdown{}
}

func (r *renderAIMarkdown) RenderExplain(out ai.EnrichOutput) string {
	return out.Explanation
}

func (r *renderAIMarkdown) RenderDoc(out ai.EnrichOutput) string {
	return out.Documentation
}
