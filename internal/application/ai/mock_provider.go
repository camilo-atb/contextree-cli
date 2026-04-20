package ai

import (
	"fmt"
	"strings"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Generate(prompt string) (string, error) {
	return "Proveedor mock activo. Configure un proveedor real (gemini u openai) para generar contenido IA.", nil
}

func (m *MockProvider) GenerateWithContext(prompt string, context PromptContext) (string, error) {
	if context.Purpose == string(PurposeDocumentation) {
		return mockDocumentationOutput(context), nil
	}

	return mockAnalysisOutput(context), nil
}

func mockAnalysisOutput(context PromptContext) string {
	var b strings.Builder

	b.WriteString("## Vision arquitectonica\n\n")
	b.WriteString(fmt.Sprintf("El sistema muestra una orientacion clara a %s con un perfil de validacion '%s'. ", context.Architecture, context.Profile))
	b.WriteString("La combinacion de capas, contratos y adaptadores indica una arquitectura orientada a evolucion incremental con separacion de responsabilidades.\n\n")

	b.WriteString("## Analisis tecnico profundo\n\n")
	b.WriteString("La evidencia del arbol de proyecto y del grafo de imports confirma boundaries tecnicos consistentes entre dominio, aplicacion y adaptadores.\n")

	if len(context.FilesByLayer) > 0 {
		b.WriteString("\nArchivos relevantes por capa:\n")
		for layer, files := range context.FilesByLayer {
			b.WriteString(fmt.Sprintf("- %s: %s\n", layer, strings.Join(files, ", ")))
		}
	}

	if len(context.ImportGraph) > 0 {
		b.WriteString("\nDependencias detectadas (muestra):\n")
		for _, edge := range context.ImportGraph[:min(6, len(context.ImportGraph))] {
			b.WriteString(fmt.Sprintf("- %s\n", edge))
		}
	}
	b.WriteString("\n")

	b.WriteString("## Riesgos reales\n\n")
	if len(context.IssueEvidence) == 0 {
		b.WriteString("- No se observan hallazgos criticos en la muestra disponible, pero se recomienda mantener controles de deriva arquitectonica en CI.\n\n")
	} else {
		hasRisk := false
		for _, is := range context.IssueEvidence {
			if is.Classification == "violation" || is.Classification == "acceptable_with_observation" {
				hasRisk = true
				b.WriteString(fmt.Sprintf("- [%s] %s (regla: %s)\n", is.Classification, is.Description, is.Rule))
				if len(is.Evidence) > 0 {
					b.WriteString(fmt.Sprintf("  Evidencia: %s\n", strings.Join(is.Evidence, "; ")))
				}
			}
		}
		if !hasRisk {
			b.WriteString("- No hay riesgos criticos activos en la muestra; los hallazgos presentes son mayormente observaciones aceptables que conviene monitorear.\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("## Recomendaciones accionables\n\n")
	b.WriteString("- Crear checks de arquitectura en CI con el perfil activo para prevenir drift de dependencias.\n")
	if hasRule(context.IssueEvidence, "mixed_responsibility") {
		b.WriteString("- Revisar boundaries en capa application para separar concerns transversales (config/logging) de casos de uso.\n")
	}
	if hasRule(context.IssueEvidence, "infra_depends_on_app") || hasRule(context.IssueEvidence, "app_depends_on_domain") {
		b.WriteString("- Definir tests de contrato por puertos para endurecer direccion de dependencias entre capas.\n")
	}
	b.WriteString("- Formalizar ADRs cuando se introduzcan nuevos adapters o reglas de acoplamiento entre capas.\n\n")

	b.WriteString("## Decisiones arquitectonicas implicitas detectadas\n\n")
	b.WriteString("- Uso de una capa de aplicacion como orquestador de casos de uso, aislando detalles de infraestructura.\n")
	b.WriteString("- Priorizacion de contratos (ports) para desacoplar integraciones tecnicas y facilitar reemplazos de adapters.\n")
	if len(context.ActiveRules) > 0 {
		b.WriteString("- Gobernanza explicita mediante reglas activas de perfil: ")
		names := make([]string, 0, min(6, len(context.ActiveRules)))
		for _, r := range context.ActiveRules[:min(6, len(context.ActiveRules))] {
			names = append(names, r.RuleName)
		}
		b.WriteString(strings.Join(names, ", "))
		b.WriteString(".\n")
	}
	b.WriteString("\n")

	b.WriteString("## Posibles evoluciones del sistema\n\n")
	b.WriteString("- Incorporar un tablero de salud arquitectonica por sprint (reglas, severidades, tendencia).\n")
	b.WriteString("- Expandir validaciones de import graph para detectar ciclos entre bounded contexts.\n")
	b.WriteString("- Conectar resultados de analisis a ADR templates y checklists de PR.\n")

	if len(context.AcceptableObservations) > 0 {
		b.WriteString("\nObservaciones aceptables (no criticas):\n")
		for _, obs := range context.AcceptableObservations[:min(4, len(context.AcceptableObservations))] {
			b.WriteString(fmt.Sprintf("- %s\n", obs))
		}
	}

	b.WriteString("\nNota: esta salida proviene de provider mock y usa contexto estructurado. Para una narracion mas profunda, configure Gemini u OpenAI.\n")

	return b.String()
}

func mockDocumentationOutput(context PromptContext) string {
	var b strings.Builder

	b.WriteString("# Arquitectura del Sistema\n\n")
	b.WriteString("## 1. Descripcion general del sistema\n\n")
	b.WriteString("Contextree es una herramienta de linea de comandos para explorar proyectos, comprender su estructura y producir salidas tecnicas en distintos formatos.\n")
	b.WriteString("Su objetivo es ayudar a desarrolladores a navegar la base de codigo, entender su organizacion y documentar el sistema con una salida util para README o documentacion interna.\n\n")
	b.WriteString("## 2. Arquitectura del sistema\n\n")
	b.WriteString(fmt.Sprintf("El proyecto esta organizado bajo una arquitectura hexagonal que separa dominio, aplicacion y adaptadores. En esta base, la capa dominante es %s y la organizacion por perfiles permite adaptar el comportamiento segun el contexto.\n\n", context.Architecture))
	b.WriteString("## 3. Estructura del proyecto\n\n")
	b.WriteString("La carpeta domain concentra las entidades y tipos nucleares; application agrupa casos de uso; adapters integra CLI, renderers y acceso al sistema de archivos; ports define contratos; shared reune utilidades transversales.\n")
	if len(context.FilesByLayer) > 0 {
		b.WriteString("\nEjemplos representativos por capa:\n")
		for layer, files := range context.FilesByLayer {
			b.WriteString(fmt.Sprintf("- %s: %s\n", layer, strings.Join(files, ", ")))
		}
	}
	b.WriteString("\n")
	b.WriteString("## 4. Flujo del sistema\n\n")
	b.WriteString("La entrada llega por CLI, el proyecto se escanea, luego se procesa el arbol y finalmente se genera la salida en Markdown, JSON o DOCX segun el comando.\n")
	b.WriteString("Ese flujo permite separar la inspeccion del codigo, la interpretacion arquitectonica y la generacion de documentos sin mezclar responsabilidades.\n\n")
	b.WriteString("## 5. Uso de puertos y adaptadores\n\n")
	b.WriteString("Los puertos definen contratos estables y los adaptadores implementan detalles concretos como filesystem, renderers y proveedores de IA.\n")
	b.WriteString("En la practica, esto permite mantener estable el nucleo mientras se sustituyen tecnicas de lectura, presentacion o enriquecimiento.\n\n")
	b.WriteString("## 6. Integracion con Inteligencia Artificial\n\n")
	b.WriteString("El AI Enricher complementa la salida con documentacion adicional mediante providers intercambiables como Gemini, OpenAI o mock.\n")
	b.WriteString("En esta capa, la IA recibe contexto estructurado del proyecto para adaptar el lenguaje y el nivel de detalle al tipo de salida solicitado.\n\n")
	b.WriteString("## 7. Decisiones de diseno relevantes\n\n")
	b.WriteString("La separacion por capas, el uso de providers y la integracion desacoplada de IA permiten evolucionar el sistema sin comprometer el nucleo.\n")
	b.WriteString("El proyecto tambien refleja una preferencia por extensibilidad gradual: sumar capacidades sin reescribir el flujo principal.\n\n")
	b.WriteString("## 8. Extensibilidad del sistema\n\n")
	b.WriteString("La estructura actual permite sumar nuevos providers, renderers, reglas o incluso otros lenguajes sin reescribir el flujo principal.\n")
	b.WriteString("Esa combinacion hace viable evolucionar desde una herramienta de analisis hacia un asistente tecnico mas amplio.\n")

	return b.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func hasRule(items []IssueEvidence, rule string) bool {
	needle := strings.ToLower(strings.TrimSpace(rule))
	for _, it := range items {
		if strings.ToLower(strings.TrimSpace(it.Rule)) == needle {
			return true
		}
	}
	return false
}
