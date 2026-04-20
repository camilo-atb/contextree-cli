package cli

import (
	"contextree/internal/adapters/output/renderer"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var bannerPrinted bool

var rootCmd = &cobra.Command{
	Use:   "contextree", // * Comando principal
	Short: "Analiza y documenta la arquitectura de proyectos",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if err := normalizeAndValidateOutput(); err != nil {
			return err
		}

		if err := normalizeAndValidateAIMode(); err != nil {
			return err
		}

		if shouldPrintBanner(cmd) && !bannerPrinted {
			printBanner()
			bannerPrinted = true
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Uso rápido:")
		fmt.Println("  contextree scan <path> [flags]")
		fmt.Println("  contextree analyze <path> [flags]")
		fmt.Println("  contextree docgen <path> [flags]")
		fmt.Println("\nPara más detalles: contextree --help")
	},
}

var outFile string
var templatePath string
var templateDocxOut string

func init() {
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "cli", "Formato de salida (cli|json|md)")
	rootCmd.PersistentFlags().BoolVar(&pretty, "pretty", false, "Aplica formato bonito cuando output=json")
	rootCmd.PersistentFlags().StringVar(&outFile, "out", "", "Guardar salida en archivo")
	rootCmd.PersistentFlags().StringVar(&profileName, "profile", "", "Perfil de arquitectura (agnostic|hexagonal-strict|clean-strict|flex|custom)")
	rootCmd.PersistentFlags().StringVar(&profileConfigPath, "profile-config", "", "Ruta del YAML de perfiles (local/CI/cliente)")
	rootCmd.PersistentFlags().StringVar(&aiMode, "ai", "", "Modo AI enrichment (off|explain|full)")
	rootCmd.PersistentFlags().BoolVar(&aiStrict, "ai-strict", false, "Falla si no hay provider real disponible (sin fallback a mock)")
	rootCmd.PersistentFlags().StringVar(&aiReadmeOut, "ai-readme", "", "Ruta de salida markdown AI (default: <path>/README.ai.md)")
	rootCmd.PersistentFlags().StringVar(&aiDocxOut, "ai-docx", "", "Ruta de salida docx AI (default: <path>/architecture.ai.docx)")
	rootCmd.PersistentFlags().StringVar(&templatePath, "template", "", "Ruta a una plantilla .docx para documentacion basada en plantilla")
	rootCmd.PersistentFlags().StringVar(&templateDocxOut, "template-docx", "", "Ruta de salida docx cuando usas --template (default: <path>/architecture.template.ai.docx)")
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func normalizeAndValidateOutput() error {
	output = strings.ToLower(strings.TrimSpace(output))

	switch output {
	case "cli", "json", "md":
		return nil
	default:
		return fmt.Errorf("valor inválido para --output/-o: %q (use cli, json o md)", output)
	}
}

func shouldPrintBanner(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}

	if cmd.Name() == "completion" || cmd.Name() == "help" {
		return false
	}

	if cmd.Flags().Changed("help") {
		return false
	}

	return true
}

func printBanner() {
	banner := `
   ██████╗ ██████╗ ███╗   ██╗████████╗███████╗██╗  ██╗████████╗██████╗ ███████╗███████╗
  ██╔════╝██╔═══██╗████╗  ██║╚══██╔══╝██╔════╝╚██╗██╔╝╚══██╔══╝██╔══██╗██╔════╝██╔════╝
  ██║     ██║   ██║██╔██╗ ██║   ██║   █████╗   ╚███╔╝    ██║   ██████╔╝█████╗  █████╗
  ██║     ██║   ██║██║╚██╗██║   ██║   ██╔══╝   ██╔██╗    ██║   ██╔══██╗██╔══╝  ██╔══╝
  ╚██████╗╚██████╔╝██║ ╚████║   ██║   ███████╗██╔╝ ██╗   ██║   ██║  ██║███████╗███████╗
   ╚═════╝ ╚═════╝ ╚═╝  ╚═══╝   ╚═╝   ╚══════╝╚═╝  ╚═╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚══════╝
`

	fmt.Println(renderer.TitleStyle.Render(banner))
	fmt.Println(renderer.SubtleStyle.Render("Analiza tu arquitectura como un pro\n"))
}
