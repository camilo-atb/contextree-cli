package analyze

import "contextree/internal/application/analyze/linter"

type AnalysisResult struct {
	Layers     []LayerInfo
	Type       string
	Profile    string
	Summary    string
	Score      int
	Issues     []linter.Issue
	Candidates []ArchitectureCandidate
}

type ArchitectureCandidate struct {
	Name       string
	Score      int
	Confidence string
	Rationale  []string
}

type LayerInfo struct {
	Name        string
	Type        string
	Description string
	Path        string
}

type ArchScore struct {
	HasDomain         bool
	HasApplication    bool
	HasInfrastructure bool
	HasPorts          bool
	HasAdapters       bool

	AppDependsOnDomain bool
	InfraDependsOnApp  bool
	DomainIndependent  bool

	Score int

	Evidence map[string][]string
}
