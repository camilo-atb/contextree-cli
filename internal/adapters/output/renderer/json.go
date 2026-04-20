package renderer

import (
	"contextree/internal/domain"
	"contextree/internal/ports/output"
	"encoding/json"
)

type renderJSON struct {
	pretty bool
}

func NewRenderJSON(pretty bool) output.Renderer {
	return &renderJSON{pretty: pretty}
}

func (r *renderJSON) Render(tree domain.Tree) string {
	var data []byte

	if r.pretty {
		data, _ = json.MarshalIndent(tree, "", "  ")
	} else {
		data, _ = json.Marshal(tree)
	}

	return string(data)
}
