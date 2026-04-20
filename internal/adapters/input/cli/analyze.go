package cli

import (
	"contextree/internal/adapters/output/filesystem"
	"contextree/internal/adapters/output/renderer"
	"contextree/internal/application/ai"
	"contextree/internal/application/analyze"
	"contextree/internal/application/scan"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var output string
var pretty bool

var analyzeCmd = &cobra.Command{
	Use:   "analyze [path]",
	Short: "Analiza la arquitectura del proyecto",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]

		// Scan
		fs := filesystem.NewOsReader()
		scanner := scan.NewScanProject(fs)

		tree, _ := scanner.Execute(scan.Config{
			Path:  path,
			Depth: -1,
		})

		// Analyze
		p, err := resolveAnalysisProfile()
		if err != nil {
			cobra.CheckErr(err)
			return
		}

		analyzer := analyze.NewAnalyzeArchitecture(p)
		result := analyzer.Execute(tree)

		// Render
		var outputStr string

		switch output {
		case "json":
			outputStr = renderer.NewRenderAnalysisJSON(pretty).Render(result)
		case "md":
			outputStr = renderer.NewAnalysisMarkdown().Render(result)
		default:
			outputStr = renderer.NewRenderAnalysisCLI().Render(result)
		}

		if aiMode != "" {
			enrichment, resolution, _, err := enrichWithAI(path, tree, result, p, ai.PurposeAnalysis)
			if err != nil {
				cobra.CheckErr(err)
				return
			}

			outputStr = renderAnalyzeWithAI(outputStr, enrichment, resolution)
		}

		if outFile != "" {
			os.WriteFile(outFile, []byte(outputStr), 0644)
		} else {
			fmt.Println(outputStr)
		}
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
}
