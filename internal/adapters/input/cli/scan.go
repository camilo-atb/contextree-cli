package cli

import (
	"contextree/internal/adapters/output/filesystem"
	"contextree/internal/adapters/output/renderer"
	"contextree/internal/application/scan"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var depth int
var ignore []string

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Muestra la estructura del proyecto",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {
		path := args[0]

		fs := filesystem.NewOsReader()
		scanner := scan.NewScanProject(fs)

		tree, _ := scanner.Execute(scan.Config{
			Path:   path,
			Depth:  depth,
			Ignore: ignore,
		})

		var outputStr string

		switch output {
		case "json":
			outputStr = renderer.NewRenderJSON(pretty).Render(tree)
		case "md":
			outputStr = renderer.NewMarckdown().Render(tree)
		default:
			outputStr = renderer.NewRenderCli().Render(tree)
		}

		if outFile != "" {
			os.WriteFile(outFile, []byte(outputStr), 0644)
		} else {
			fmt.Println(outputStr)
		}
	},
}

func init() {
	scanCmd.Flags().IntVar(&depth, "depth", -1, "Profundidad del árbol")
	scanCmd.Flags().StringSliceVar(&ignore, "ignore", []string{}, "Archivos a ignorar")

	rootCmd.AddCommand(scanCmd)
}
