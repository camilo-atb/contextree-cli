package ai

import (
	"contextree/internal/application/analyze"
	"contextree/internal/application/analyze/profile"
	"contextree/internal/domain"
	"fmt"
	"strings"
)

type Enricher struct {
	provider AIProvider
}

func NewEnricher(provider AIProvider) *Enricher {
	return &Enricher{provider: provider}
}

func (e *Enricher) Enrich(req EnrichRequest) (EnrichOutput, error) {
	out := EnrichOutput{Mode: req.Mode}

	switch req.Mode {
	case ModeExplain:
		explain, err := e.explainWithContext(req.ProjectPath, req.Tree, req.Result, req.Profile, req.Purpose)
		if err != nil {
			return EnrichOutput{}, err
		}
		out.Explanation = explain
	case ModeDoc:
		doc, err := e.documentWithContext(req.ProjectPath, req.Tree, req.Result, req.Profile, req.Purpose, ModeDoc)
		if err != nil {
			return EnrichOutput{}, err
		}
		out.Documentation = doc
	case ModeFull:
		doc, err := e.documentWithContext(req.ProjectPath, req.Tree, req.Result, req.Profile, req.Purpose, ModeFull)
		if err != nil {
			return EnrichOutput{}, err
		}
		out.Documentation = doc
	default:
		return EnrichOutput{}, fmt.Errorf("modo AI no soportado: %q", req.Mode)
	}

	return out, nil
}

func (e *Enricher) explain(result analyze.AnalysisResult) (string, error) {
	return e.explainWithContext("", domain.Tree{}, result, profile.ResolvedProfile{}, PurposeAnalysis)
}

func (e *Enricher) explainWithContext(projectPath string, tree domain.Tree, result analyze.AnalysisResult, activeProfile profile.ResolvedProfile, purpose Purpose) (string, error) {
	prompt := buildAnalysisPrompt()
	ctx := BuildPromptContext(projectPath, purpose, ModeExplain, result, tree, activeProfile, nil)
	return e.generate(prompt, ctx)
}

func (e *Enricher) document(projectPath string, result analyze.AnalysisResult) (string, error) {
	return e.documentWithContext(projectPath, domain.Tree{}, result, profile.ResolvedProfile{}, PurposeDocumentation, ModeDoc)
}

func (e *Enricher) documentWithContext(projectPath string, tree domain.Tree, result analyze.AnalysisResult, activeProfile profile.ResolvedProfile, purpose Purpose, mode Mode) (string, error) {
	ctx := BuildPromptContext(projectPath, purpose, mode, result, tree, activeProfile, nil)
	prompt := buildDocumentationPrompt(ctx)
	return e.generate(prompt, ctx)
}

func (e *Enricher) generate(prompt string, ctx PromptContext) (string, error) {
	return withAIRetry(func() (string, error) {
		if p, ok := e.provider.(ContextualAIProvider); ok {
			return p.GenerateWithContext(prompt, ctx)
		}
		return e.provider.Generate(prompt)
	})
}

func buildAnalysisPrompt() string {
	var b strings.Builder

	b.WriteString("Actua como un auditor de arquitectura de software.\n")
	b.WriteString("Tu tarea es analizar la estructura del sistema y evaluar si cumple con los principios de la arquitectura detectada.\n")
	b.WriteString("Debes detectar problemas reales, identificar riesgos tecnicos, analizar dependencias entre capas, validar reglas arquitectonicas y usar evidencia concreta (archivos, imports).\n")
	b.WriteString("Puedes criticar, detectar inconsistencias y dar recomendaciones accionables.\n")
	b.WriteString("No debes explicar el sistema como documentacion ni redactar como README.\n")
	b.WriteString("Tu salida es un analisis tecnico, no documentacion.\n")
	b.WriteString("Usa exclusivamente la evidencia del contexto y no inventes datos ni rutas.\n")
	b.WriteString("Si la evidencia es insuficiente, indicalo explicitamente.\n\n")
	b.WriteString("Usa estas secciones exactas:\n")
	b.WriteString("## Vision arquitectonica\n")
	b.WriteString("## Analisis tecnico profundo\n")
	b.WriteString("## Riesgos reales\n")
	b.WriteString("## Recomendaciones accionables\n")
	b.WriteString("## Decisiones arquitectonicas implicitas detectadas\n")
	b.WriteString("## Posibles evoluciones del sistema\n\n")
	b.WriteString("Enfoca el contenido en decisiones tecnicas concretas, trade-offs, sostenibilidad de la arquitectura y discrepancias fundamentadas con el analizador cuando aplique.\n")

	return b.String()
}

func buildDocumentationPrompt(ctx PromptContext) string {
	var b strings.Builder

	b.WriteString("Actua como un arquitecto de software senior encargado de redactar documentacion tecnica oficial para un proyecto backend.\n")
	b.WriteString("Tu tarea es generar un documento claro, estructurado y profesional que explique el sistema. Este documento sera utilizado como README o documentacion tecnica para desarrolladores.\n")
	b.WriteString("IMPORTANTE:\n")
	b.WriteString("- NO estas realizando un analisis arquitectonico.\n")
	b.WriteString("- NO debes evaluar si el sistema esta bien o mal.\n")
	b.WriteString("- NO debes mencionar errores, issues, reglas, validaciones ni advertencias.\n")
	b.WriteString("- NO debes usar lenguaje de auditoria (ej: problema, riesgo, violacion, hallazgo).\n")
	b.WriteString("- NO debes repetir literalmente el analisis automatico ni su estructura.\n")
	b.WriteString("- NO debes listar dependencias sin contexto.\n")
	b.WriteString("- NO debes generar recomendaciones.\n")
	b.WriteString("Tu enfoque debe ser completamente explicativo, no critico.\n\n")
	b.WriteString("CONTEXTO DISPONIBLE:\n")
	b.WriteString("Se te proporciona informacion estructurada del proyecto que incluye:\n")
	b.WriteString("- Arbol de directorios\n")
	b.WriteString("- Capas detectadas (domain, application, adapters)\n")
	b.WriteString("- Dependencias entre modulos\n")
	b.WriteString("- Componentes del sistema (scan, analyze, docgen, ai, renderer, etc.)\n")
	b.WriteString("- Uso de puertos y adaptadores\n")
	b.WriteString("- Integracion con proveedores de IA (OpenAI, Gemini, mock)\n")
	b.WriteString("Debes usar este contexto para explicar el sistema, no para evaluarlo.\n\n")
	b.WriteString("ESTRUCTURA OBLIGATORIA DEL DOCUMENTO:\n")
	if len(ctx.TemplateHeadings) > 0 {
		for _, heading := range ctx.TemplateHeadings {
			b.WriteString("## ")
			b.WriteString(heading)
			b.WriteString("\n")
		}
		b.WriteString("\nDebes usar exactamente esos titulos y ese orden. No agregues secciones nuevas ni omitas secciones.\n\n")
	} else {
		b.WriteString("## 1. Descripcion general del sistema\n")
		b.WriteString("## 2. Arquitectura del sistema\n")
		b.WriteString("## 3. Estructura del proyecto\n")
		b.WriteString("## 4. Flujo del sistema\n")
		b.WriteString("## 5. Uso de puertos y adaptadores\n")
		b.WriteString("## 6. Integracion con Inteligencia Artificial\n")
		b.WriteString("## 7. Decisiones de diseno relevantes\n")
		b.WriteString("## 8. Extensibilidad del sistema\n\n")
	}
	b.WriteString("ESTILO DE REDACCION:\n")
	b.WriteString("- Profesional y tecnico\n")
	b.WriteString("- Claro y pedagogico\n")
	b.WriteString("- Explicativo, como documentacion real de empresa\n")
	b.WriteString("- Evitar redundancia\n")
	b.WriteString("- Usar ejemplos cuando sea util\n")
	b.WriteString("- No inventar informacion fuera del contexto\n\n")
	b.WriteString("FORMATO DE SALIDA:\n")
	b.WriteString("- Markdown (.md)\n")
	b.WriteString("- Entrega un unico documento completo en una sola respuesta\n")
	b.WriteString("- Listo para ser usado como README o documento tecnico\n")

	return b.String()
}
