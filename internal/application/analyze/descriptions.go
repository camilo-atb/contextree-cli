package analyze

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/domain"
	"fmt"
)

func describeLayer(layer string, node domain.Node) string {
	switch layer {

	case "domain":
		return "Contiene la lógica de negocio pura y entidades del dominio."

	case "application":
		desc := "Orquesta los casos de uso"

		if containsAny(node, "usecase", "service") {
			desc += " (casos de uso detectados)"
		}

		return desc

	case "infrastructure":
		desc := "Implementa detalles técnicos"

		if containsAny(node, "http", "handler", "api") {
			desc += ", APIs"
		}

		if containsAny(node, "repo", "repository", "dao") {
			desc += ", persistencia"
		}

		if containsAny(node, "db", "mongo", "sql") {
			desc += ", base de datos"
		}

		if containsAny(node, "fs", "file") {
			desc += ", filesystem"
		}

		return desc

	default:
		return "Capa no identificada"
	}
}

func buildSummary(issues []linter.Issue, score int, arch string) string {

	out := ""

	out += fmt.Sprintf("Nivel de arquitectura: %d/10\n", score)
	out += "Patrón detectado: " + arch + "\n\n"

	out += "Diagnóstico:\n"

	for _, i := range issues {

		icon := "✔"

		switch i.Severity {
		case "error":
			icon = "✖"
		case "warning":
			icon = "!"
		}

		out += fmt.Sprintf("%s %s\n", icon, i.Description)

		for _, e := range i.Evidence {
			out += "   → " + e + "\n"
		}

		out += "\n"
	}

	out += "Nota: esta evaluacion usa reglas heuristicas y puede requerir calibracion por dominio/proyecto.\n"

	return out
}
