package config

import "gopkg.in/yaml.v3"

type Config struct {
	Path           string
	Output         string
	Depth          int
	Ignore         []string
	Pretty         bool
	OutFile        string
	Analyze        bool
	DocGen         bool
	DefaultProfile string                   `yaml:"default_profile"`
	Profiles       map[string]ProfileConfig `yaml:"profiles"`
	Analysis       AnalysisConfig           `yaml:"analysis"`
	AI             AIConfig                 `yaml:"ai"`
}

type AIConfig struct {
	Provider       string   `yaml:"provider"`
	Model          string   `yaml:"model"`
	APIKeyEnv      string   `yaml:"api_key_env"`
	BaseURL        string   `yaml:"base_url"`
	FallbackToMock bool     `yaml:"fallback_to_mock"`
	FallbackChain  []string `yaml:"fallback_chain"`
}

type AnalysisConfig struct {
	DefaultProfile string                   `yaml:"default_profile"`
	Profiles       map[string]ProfileConfig `yaml:"profiles"`
}

type ProfileConfig struct {
	Name        string                       `yaml:"name"`
	Description string                       `yaml:"description"`
	Rules       map[string]RuleProfileConfig `yaml:"rules"`
	Exclude     []string                     `yaml:"exclude"`
	Relaxed     bool                         `yaml:"relaxed"`
}

type RuleProfileConfig struct {
	Enabled  *bool          `yaml:"enabled"`
	Severity string         `yaml:"severity"`
	Options  map[string]any `yaml:"options"`
	Exclude  []string       `yaml:"exclude"`
	Relaxed  bool           `yaml:"relaxed"`
}

func (r *RuleProfileConfig) UnmarshalYAML(value *yaml.Node) error {
	if value == nil {
		return nil
	}

	if value.Kind == yaml.ScalarNode {
		var sev string
		if err := value.Decode(&sev); err != nil {
			return err
		}
		r.Severity = sev
		r.Enabled = boolPtr(true)
		return nil
	}

	type raw RuleProfileConfig
	var aux raw
	if err := value.Decode(&aux); err != nil {
		return err
	}

	*r = RuleProfileConfig(aux)

	if r.Enabled == nil {
		r.Enabled = boolPtr(true)
	}

	return nil
}

func boolPtr(v bool) *bool {
	return &v
}
