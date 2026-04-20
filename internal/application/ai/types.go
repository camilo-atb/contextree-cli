package ai

import (
	"contextree/internal/application/analyze"
	"contextree/internal/application/analyze/profile"
	"contextree/internal/domain"
)

type Mode string

type Purpose string

const (
	ModeOff     Mode = "off"
	ModeExplain Mode = "explain"
	ModeDoc     Mode = "doc"
	ModeFull    Mode = "full"

	PurposeAnalysis      Purpose = "analysis"
	PurposeDocumentation Purpose = "documentation"
)

type EnrichRequest struct {
	ProjectPath      string
	Tree             domain.Tree
	Result           analyze.AnalysisResult
	Profile          profile.ResolvedProfile
	TemplateHeadings []string
	Mode             Mode
	Purpose          Purpose
}

type EnrichOutput struct {
	Mode          Mode   `json:"mode"`
	Explanation   string `json:"explanation,omitempty"`
	Documentation string `json:"documentation,omitempty"`
}

func IsValidMode(mode string) bool {
	switch Mode(mode) {
	case "", ModeOff, ModeExplain, ModeDoc, ModeFull:
		return true
	default:
		return false
	}
}
