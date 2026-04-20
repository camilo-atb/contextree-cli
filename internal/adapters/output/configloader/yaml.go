package configloader

import (
	"contextree/internal/application/config"
	"contextree/internal/ports/output"
	"os"

	"gopkg.in/yaml.v3"
)

type configLoaderYAML struct{}

func NewconfigLoaderYAML() output.ConfigLoader {
	return &configLoaderYAML{}
}

func (y *configLoaderYAML) Load(path string) (config.Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return config.Config{}, err
	}

	var cfg config.Config

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return config.Config{}, err
	}

	return cfg, nil
}

func MergeConfig(base, override config.Config) config.Config {
	if override.Path != "" {
		base.Path = override.Path
	}
	if override.Output != "" {
		base.Output = override.Output
	}
	if override.Depth != 0 {
		base.Depth = override.Depth
	}
	if len(override.Ignore) > 0 {
		base.Ignore = override.Ignore
	}
	if override.OutFile != "" {
		base.OutFile = override.OutFile
	}
	if override.Pretty {
		base.Pretty = true
	}
	if override.Analyze {
		base.Analyze = true
	}
	if override.DocGen {
		base.DocGen = true
	}
	if override.DefaultProfile != "" {
		base.DefaultProfile = override.DefaultProfile
	}
	if len(override.Profiles) > 0 {
		base.Profiles = override.Profiles
	}
	if override.Analysis.DefaultProfile != "" {
		base.Analysis.DefaultProfile = override.Analysis.DefaultProfile
	}
	if len(override.Analysis.Profiles) > 0 {
		base.Analysis.Profiles = override.Analysis.Profiles
	}
	if override.AI.Provider != "" {
		base.AI.Provider = override.AI.Provider
	}
	if override.AI.Model != "" {
		base.AI.Model = override.AI.Model
	}
	if override.AI.APIKeyEnv != "" {
		base.AI.APIKeyEnv = override.AI.APIKeyEnv
	}
	if override.AI.BaseURL != "" {
		base.AI.BaseURL = override.AI.BaseURL
	}
	if override.AI.FallbackToMock {
		base.AI.FallbackToMock = true
	}
	return base
}
