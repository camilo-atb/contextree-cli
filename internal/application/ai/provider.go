package ai

type AIProvider interface {
	Generate(prompt string) (string, error)
}

type ContextualAIProvider interface {
	GenerateWithContext(prompt string, context PromptContext) (string, error)
}

type ProviderUsageReporter interface {
	LastProviderName() string
}

type PromptContext struct {
	ProjectPath            string              `json:"projectPath"`
	Mode                   string              `json:"mode"`
	Purpose                string              `json:"purpose"`
	SectionTitle           string              `json:"sectionTitle,omitempty"`
	TemplateHeadings       []string            `json:"templateHeadings,omitempty"`
	Architecture           string              `json:"architecture"`
	Profile                string              `json:"profile"`
	TopCandidates          []string            `json:"topCandidates,omitempty"`
	LayerKinds             []string            `json:"layerKinds,omitempty"`
	FilesByLayer           map[string][]string `json:"filesByLayer,omitempty"`
	ProjectStructure       []string            `json:"projectStructure,omitempty"`
	ImportGraph            []string            `json:"importGraph,omitempty"`
	IssueSummary           map[string]int      `json:"issueSummary,omitempty"`
	IssueEvidence          []IssueEvidence     `json:"issueEvidence,omitempty"`
	AcceptableObservations []string            `json:"acceptableObservations,omitempty"`
	KeyFindings            []string            `json:"keyFindings,omitempty"`
	ActiveRules            []RuleContext       `json:"activeRules,omitempty"`
	Hints                  map[string]string   `json:"hints,omitempty"`
}

type RuleContext struct {
	RuleName string   `json:"ruleName"`
	Enabled  bool     `json:"enabled"`
	Severity string   `json:"severity,omitempty"`
	Relaxed  bool     `json:"relaxed,omitempty"`
	Exclude  []string `json:"exclude,omitempty"`
	Options  []string `json:"options,omitempty"`
}

type IssueEvidence struct {
	Rule           string   `json:"rule"`
	Type           string   `json:"type"`
	Severity       string   `json:"severity"`
	Description    string   `json:"description"`
	Passed         bool     `json:"passed"`
	Evidence       []string `json:"evidence,omitempty"`
	Classification string   `json:"classification,omitempty"`
}

type ProviderResolution struct {
	Provider string
	IsMock   bool
}
