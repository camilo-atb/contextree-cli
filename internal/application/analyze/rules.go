package analyze

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"contextree/internal/shared/treeutils"
	"contextree/internal/shared/utils"
	"go/parser"
	"go/token"

	"strings"
)

var layerMap = map[string]string{
	"domain": "domain",
	"model":  "domain",
	"entity": "domain",

	"application": "application",
	"usecase":     "application",
	"service":     "application",

	"infrastructure": "infrastructure",
	"infra":          "infrastructure",
	"adapter":        "infrastructure",
	"repository":     "infrastructure",
}

func buildScore(tree domain.Tree) ArchScore {
	nodes := treeutils.Flatten(tree.Root)

	score := ArchScore{DomainIndependent: true}

	for _, n := range nodes {
		if shouldIgnore(n.Path) {
			continue
		}

		if n.IsDir {
			layer := detectLayer(n.Name)

			switch layer {
			case "domain":
				score.HasDomain = true
			case "application":
				score.HasApplication = true
			case "infrastructure":
				score.HasInfrastructure = true
			}

			lname := strings.ToLower(n.Name)
			if strings.Contains(lname, "adapter") {
				score.HasAdapters = true
			}

			if isPortsFolder(n.Path, n.Name) {
				score.HasPorts = true
			}

			continue
		}

		if !strings.HasSuffix(strings.ToLower(n.Name), ".go") {
			continue
		}

		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, n.Path, nil, parser.ImportsOnly)
		if err != nil {
			continue
		}

		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, "\"")

			if utils.IsInLayer(n.Path, "application") && strings.Contains(path, "internal/domain") {
				score.AppDependsOnDomain = true
			}

			if (strings.Contains(strings.ToLower(n.Path), "adapter") || utils.IsInLayer(n.Path, "infrastructure")) && utils.IsInLayer(path, "application") {
				score.InfraDependsOnApp = true
			}

			if utils.IsInLayer(n.Path, "domain") && (strings.Contains(path, "internal/adapters") || strings.Contains(path, "internal/application")) {
				score.DomainIndependent = false
			}
		}
	}

	return score
}

func isPortsFolder(path string, name string) bool {
	name = strings.ToLower(name)
	path = strings.ToLower(path)

	if name == "ports" || strings.Contains(name, "port") {
		return true
	}

	return strings.Contains(path, "/ports/") ||
		strings.Contains(path, "\\ports\\") ||
		strings.Contains(path, "/contracts/") ||
		strings.Contains(path, "\\contracts\\") ||
		strings.Contains(path, "/boundaries/") ||
		strings.Contains(path, "\\boundaries\\")
}

func calculateScore(issues []linter.Issue) int {
	score := 10

	for _, i := range issues {
		switch i.Severity {
		case "error":
			score -= 4
		case "warning":
			score -= 2
		}
	}

	if score < 0 {
		score = 0
	}

	return score
}

func extractLayers(tree domain.Tree) []LayerInfo {

	nodes := treeutils.Flatten(tree.Root)
	var layers []LayerInfo

	seen := make(map[string]bool)

	for _, n := range nodes {

		if !n.IsDir {
			continue
		}

		layerType := detectLayer(n.Name)

		if layerType == "unknown" {
			continue
		}

		if seen[n.Path] {
			continue
		}

		seen[n.Path] = true

		layers = append(layers, LayerInfo{
			Name:        n.Name,
			Type:        layerType,
			Description: describeLayer(layerType, n),
			Path:        n.Path,
		})
	}

	return layers
}

func shouldIgnore(path string) bool {
	path = strings.ToLower(path)

	return strings.Contains(path, "/internal/application/analyze/") ||
		strings.Contains(path, "\\internal\\application\\analyze\\")
}
