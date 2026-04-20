package analyze

import "fmt"

func GenerateMermaid(result AnalysisResult) string {
	var out string

	out += "```mermaid\n"
	out += "graph TB\n"

	out += "  classDef cDomain fill:#fbcfe8,stroke:#be185d,stroke-width:2px;\n"
	out += "  classDef cApp fill:#bfdbfe,stroke:#1d4ed8,stroke-width:2px;\n"
	out += "  classDef cInfra fill:#bbf7d0,stroke:#15803d,stroke-width:2px;\n\n"

	layersByType := make(map[string][]LayerInfo)
	for _, l := range result.Layers {
		layersByType[l.Type] = append(layersByType[l.Type], l)
	}

	order := []string{"domain", "application", "infrastructure"}

	for _, t := range order {
		layers, ok := layersByType[t]
		if !ok {
			continue
		}

		title := ""
		class := ""
		switch t {
		case "domain":
			title = "Core Domain"
			class = "cDomain"
		case "application":
			title = "Application Services"
			class = "cApp"
		case "infrastructure":
			title = "Infrastructure / Adapters"
			class = "cInfra"
		}

		out += "  subgraph " + t + " [" + title + "]\n"
		for i, l := range layers {
			nodeID := fmt.Sprintf("%s_%d", t, i)
			out += fmt.Sprintf("    %s[\"%s\"]:::%s\n", nodeID, l.Name, class)
		}
		out += "  end\n\n"
	}

	// Relaciones entre contenedores
	if _, hasDom := layersByType["domain"]; hasDom {
		if _, hasApp := layersByType["application"]; hasApp {
			out += "  domain --> application\n"
		}
	}
	if _, hasApp := layersByType["application"]; hasApp {
		if _, hasInfra := layersByType["infrastructure"]; hasInfra {
			out += "  application --> infrastructure\n"
		}
	}

	out += "```\n"
	return out
}
