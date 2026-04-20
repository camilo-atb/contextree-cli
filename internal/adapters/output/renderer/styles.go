package renderer

import "github.com/charmbracelet/lipgloss"

var (
	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")).
			Bold(true)

	WarnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11"))

	FolderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("220"))

	SuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42"))

	SubtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)
