package cli

import (
	cfgloader "contextree/internal/adapters/output/configloader"
	"contextree/internal/application/analyze/profile"
	"contextree/internal/application/config"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var profileName string
var profileConfigPath string

const profileConfigEnv = "CONTEXTREE_PROFILE_CONFIG"
const profileEnv = "CONTEXTREE_PROFILE"

func resolveAnalysisProfile() (profile.ResolvedProfile, error) {
	cfg, err := loadConfigForProfiles()
	if err != nil {
		return profile.ResolvedProfile{}, err
	}

	name := strings.ToLower(strings.TrimSpace(profileName))
	if name == "" {
		envProfile := strings.ToLower(strings.TrimSpace(os.Getenv(profileEnv)))
		if envProfile != "" {
			name = envProfile
		}
	}

	if name == "" {
		name = profile.ResolveDefault(cfg)
	}

	return profile.Resolve(name, cfg)
}

func loadConfigForProfiles() (config.Config, error) {
	loader := cfgloader.NewconfigLoaderYAML()

	explicit := strings.TrimSpace(profileConfigPath)
	if explicit != "" {
		cfg, err := loader.Load(explicit)
		if err != nil {
			return config.Config{}, fmt.Errorf("no se pudo cargar --profile-config %q: %w", explicit, err)
		}
		return cfg, nil
	}

	envPath := strings.TrimSpace(os.Getenv(profileConfigEnv))
	if envPath != "" {
		cfg, err := loader.Load(envPath)
		if err != nil {
			return config.Config{}, fmt.Errorf("no se pudo cargar %s=%q: %w", profileConfigEnv, envPath, err)
		}
		return cfg, nil
	}

	for _, candidate := range configCandidates() {
		cfg, err := loader.Load(candidate)
		if err == nil {
			return cfg, nil
		}
	}

	return config.Config{}, nil
}

func configCandidates() []string {
	return []string{
		"configs/contextree.yaml",
		"configs/contextree.yml",
		"contextree.yaml",
		"contextree.yml",
		filepath.Clean("../configs/contextree.yaml"),
		filepath.Clean("../configs/contextree.yml"),
		filepath.Clean("../../configs/contextree.yaml"),
		filepath.Clean("../../configs/contextree.yml"),
	}
}
