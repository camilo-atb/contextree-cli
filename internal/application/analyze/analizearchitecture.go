package analyze

import (
	"contextree/internal/application/analyze/linter"
	"contextree/internal/application/analyze/linter/rulesl"
	"contextree/internal/application/analyze/profile"
	"contextree/internal/domain"
)

type AnalyzeArchitecture struct {
	profile profile.ResolvedProfile
}

func NewAnalyzeArchitecture(p profile.ResolvedProfile) *AnalyzeArchitecture {
	return &AnalyzeArchitecture{profile: p}
}

func (a *AnalyzeArchitecture) Execute(tree domain.Tree) AnalysisResult {

	score := buildScore(tree)

	engine := linter.NewEngine([]linter.Rule{
		rulesl.NewDomainIndependenceRule(),
		rulesl.NewPortsExistRule(),
		rulesl.NewAppDependsOnDomainRule(),
		rulesl.NewInfraDependsOnAppRule(),
		rulesl.NewMixedResponsibilityRule(),
	})

	issues := engine.Run(tree, a.profile)

	arch, candidates := detectArchitecture(score)

	finalScore := calculateScore(issues)

	summary := buildSummary(issues, finalScore, arch)

	layers := extractLayers(tree)

	return AnalysisResult{
		Layers:     layers,
		Type:       arch,
		Profile:    a.profile.Name,
		Summary:    summary,
		Score:      finalScore,
		Issues:     issues,
		Candidates: candidates,
	}
}
