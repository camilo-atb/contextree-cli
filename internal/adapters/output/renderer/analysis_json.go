package renderer

import (
	"contextree/internal/application/analyze"
	"encoding/json"
)

type renderAnalysisJSON struct {
	pretty bool
}

func NewRenderAnalysisJSON(pretty bool) *renderAnalysisJSON {
	return &renderAnalysisJSON{pretty: pretty}
}

func (r *renderAnalysisJSON) Render(result analyze.AnalysisResult) string {
	var data []byte

	if r.pretty {
		data, _ = json.MarshalIndent(result, "", "  ")
	} else {
		data, _ = json.Marshal(result)
	}

	return string(data)
}
