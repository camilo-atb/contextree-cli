package cli

import (
	docxadapter "contextree/internal/adapters/output/docx"
	"contextree/internal/adapters/output/filesystem"
	"contextree/internal/adapters/output/renderer"
	"contextree/internal/application/ai"
	"contextree/internal/application/analyze"
	appdocgen "contextree/internal/application/docgen"
	"contextree/internal/application/scan"
	outputport "contextree/internal/ports/output"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var docgenCmd = &cobra.Command{
	Use:   "docgen [path]",
	Short: "Genera documentación completa del proyecto",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]

		fs := filesystem.NewOsReader()
		scanner := scan.NewScanProject(fs)

		tree, _ := scanner.Execute(scan.Config{
			Path:  path,
			Depth: -1,
		})

		p, err := resolveAnalysisProfile()
		if err != nil {
			cobra.CheckErr(err)
			return
		}

		analyzer := analyze.NewAnalyzeArchitecture(p)
		result := analyzer.Execute(tree)

		var outputStr string
		var templateHeadings []appdocgen.TemplateHeading
		if strings.TrimSpace(templatePath) != "" {
			headings, err := docxadapter.ReadTemplateHeadings(templatePath)
			if err != nil {
				cobra.CheckErr(fmt.Errorf("no se pudo leer plantilla docx %q: %w", templatePath, err))
				return
			}
			templateHeadings = headings
		}

		switch output {
		case "json":
			doc := map[string]any{
				"tree":     tree,
				"analysis": result,
			}

			var data []byte
			if pretty {
				data, _ = json.MarshalIndent(doc, "", "  ")
			} else {
				data, _ = json.Marshal(doc)
			}

			outputStr = string(data)
		case "md":
			treeRenderer := renderer.NewMarckdown()
			analysisRenderer := renderer.NewAnalysisMarkdown()
			outputStr = appdocgen.NewDocGen(treeRenderer, analysisRenderer).Execute(tree, result)
		default:
			var treeRenderer outputport.Renderer = renderer.NewRenderCli()
			var analysisRenderer outputport.AnalysisRenderer = renderer.NewRenderAnalysisCLI()
			outputStr = appdocgen.NewDocGen(treeRenderer, analysisRenderer).Execute(tree, result)
		}

		if aiMode != "" {
			enrichment, resolution, _, err := enrichWithAIWithTemplate(path, tree, result, p, ai.PurposeDocumentation, templateHeadingsToStrings(templateHeadings))
			if err != nil {
				cobra.CheckErr(err)
				return
			}

			aiTitle := aiBlockTitle(resolution.Provider)

			if output == "json" {
				payload := map[string]any{
					"tree":     tree,
					"analysis": result,
					"ai":       enrichment,
				}
				if resolution.IsMock {
					payload["ai_warning"] = mockModeWarning
				}
				var data []byte
				if pretty {
					data, _ = json.MarshalIndent(payload, "", "  ")
				} else {
					data, _ = json.Marshal(payload)
				}
				outputStr = string(data)
			} else {
				if resolution.IsMock {
					if strings.TrimSpace(outFile) == "" && output == "cli" {
						outputStr += "\n\n" + renderer.WarnStyle.Render("Warning") + "\n\n" + mockModeWarning
					} else {
						outputStr += "\n\n## Warning\n\n" + mockModeWarning
					}
				}
				md := renderer.NewRenderAIMarkdown()
				if enrichment.Documentation != "" {
					if strings.TrimSpace(outFile) == "" && output == "cli" {
						outputStr += "\n\n" + renderer.TitleStyle.Render(aiTitle) + "\n\n"
					} else {
						outputStr += "\n\n## " + aiTitle + "\n\n"
					}
					outputStr += md.RenderDoc(enrichment)
				}
			}

			if err := writeAIDocArtifactsWithTemplate(path, enrichment, templateHeadings, aiTitle); err != nil {
				cobra.CheckErr(err)
				return
			}
		}

		if outFile != "" {
			os.WriteFile(outFile, []byte(outputStr), 0644)
		} else {
			fmt.Println(outputStr)
		}
	},
}

func init() {
	rootCmd.AddCommand(docgenCmd)
}

func templateHeadingsToStrings(headings []appdocgen.TemplateHeading) []string {
	if len(headings) == 0 {
		return nil
	}

	values := make([]string, 0, len(headings))
	for _, heading := range headings {
		values = append(values, heading.Title)
	}

	return values
}
