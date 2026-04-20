package profile

import (
	"contextree/internal/application/config"
	"fmt"
	"strings"
)

type ResolvedProfile struct {
	Name        string
	Description string
	Rules       map[string]RulePolicy
	Exclude     []string
	Relaxed     bool
}

type RulePolicy struct {
	Enabled  bool
	Severity string
	Options  map[string]any
	Exclude  []string
	Relaxed  bool
}

func Resolve(profileName string, cfg config.Config) (ResolvedProfile, error) {
	name := strings.TrimSpace(strings.ToLower(profileName))
	if name == "" {
		name = "agnostic"
	}

	if name == "agnostic" {
		p := builtinAgnostic()
		return mergeWithCustom(p, pickConfigProfile(cfg, name)), nil
	}

	if builtin, ok := builtinProfiles()[name]; ok {
		p := cloneProfile(builtin)
		return mergeWithCustom(p, pickConfigProfile(cfg, name)), nil
	}

	if custom, ok := findCustomProfile(cfg, name); ok {
		p := cloneProfile(builtinAgnostic())
		p.Name = name
		return mergeWithCustom(p, custom), nil
	}

	return ResolvedProfile{}, fmt.Errorf("perfil no encontrado: %q", profileName)
}

func ResolveDefault(cfg config.Config) string {
	if cfg.Analysis.DefaultProfile != "" {
		return strings.ToLower(strings.TrimSpace(cfg.Analysis.DefaultProfile))
	}
	if cfg.DefaultProfile != "" {
		return strings.ToLower(strings.TrimSpace(cfg.DefaultProfile))
	}
	return "agnostic"
}

func pickConfigProfile(cfg config.Config, name string) config.ProfileConfig {
	if p, ok := findCustomProfile(cfg, name); ok {
		return p
	}
	return config.ProfileConfig{}
}

func findCustomProfile(cfg config.Config, name string) (config.ProfileConfig, bool) {
	if cfg.Analysis.Profiles != nil {
		if p, ok := cfg.Analysis.Profiles[name]; ok {
			return p, true
		}
	}
	if cfg.Profiles != nil {
		if p, ok := cfg.Profiles[name]; ok {
			return p, true
		}
	}
	return config.ProfileConfig{}, false
}

func mergeWithCustom(base ResolvedProfile, custom config.ProfileConfig) ResolvedProfile {
	if custom.Name != "" {
		base.Name = custom.Name
	}
	if custom.Description != "" {
		base.Description = custom.Description
	}
	if custom.Relaxed {
		base.Relaxed = true
	}
	if len(custom.Exclude) > 0 {
		base.Exclude = append(base.Exclude, custom.Exclude...)
	}

	if len(custom.Rules) == 0 {
		return base
	}

	if base.Rules == nil {
		base.Rules = map[string]RulePolicy{}
	}

	for ruleName, ruleCfg := range custom.Rules {
		key := normalizeRuleName(ruleName)
		policy, ok := base.Rules[key]
		if !ok {
			policy = RulePolicy{Enabled: true}
		}

		if ruleCfg.Enabled != nil {
			policy.Enabled = *ruleCfg.Enabled
		}
		if ruleCfg.Severity != "" {
			policy.Severity = normalizeSeverity(ruleCfg.Severity)
		}
		if len(ruleCfg.Options) > 0 {
			if policy.Options == nil {
				policy.Options = map[string]any{}
			}
			for k, v := range ruleCfg.Options {
				policy.Options[strings.ToLower(strings.TrimSpace(k))] = v
			}
		}
		if len(ruleCfg.Exclude) > 0 {
			policy.Exclude = append(policy.Exclude, ruleCfg.Exclude...)
		}
		if ruleCfg.Relaxed {
			policy.Relaxed = true
		}

		base.Rules[key] = policy
	}

	return base
}

func normalizeRuleName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func normalizeSeverity(sev string) string {
	s := strings.ToLower(strings.TrimSpace(sev))
	switch s {
	case "error", "warning", "info":
		return s
	default:
		return ""
	}
}

func cloneProfile(p ResolvedProfile) ResolvedProfile {
	c := ResolvedProfile{
		Name:        p.Name,
		Description: p.Description,
		Exclude:     append([]string{}, p.Exclude...),
		Relaxed:     p.Relaxed,
		Rules:       map[string]RulePolicy{},
	}

	for k, v := range p.Rules {
		cp := RulePolicy{
			Enabled:  v.Enabled,
			Severity: v.Severity,
			Exclude:  append([]string{}, v.Exclude...),
			Relaxed:  v.Relaxed,
		}
		if len(v.Options) > 0 {
			cp.Options = map[string]any{}
			for ok, ov := range v.Options {
				cp.Options[ok] = ov
			}
		}
		c.Rules[k] = cp
	}

	return c
}

func builtinAgnostic() ResolvedProfile {
	return ResolvedProfile{
		Name:        "agnostic",
		Description: "Analisis descriptivo con sesgo minimo y reglas no estrictas",
		Rules: map[string]RulePolicy{
			"domain_independence": {Enabled: true},
			"ports_exist":         {Enabled: true},
			"app_depends_on_domain": {
				Enabled: true,
			},
			"infra_depends_on_app": {Enabled: true},
			"mixed_responsibility": {Enabled: true},
		},
	}
}

func builtinProfiles() map[string]ResolvedProfile {
	return map[string]ResolvedProfile{
		"hexagonal-strict": {
			Name:        "hexagonal-strict",
			Description: "Exige puertos explicitos, dominio independiente y contratos claros",
			Rules: map[string]RulePolicy{
				"domain_independence": {
					Enabled:  true,
					Severity: "error",
				},
				"ports_exist": {
					Enabled:  true,
					Severity: "error",
				},
				"app_depends_on_domain": {
					Enabled:  true,
					Severity: "error",
				},
				"infra_depends_on_app": {
					Enabled:  true,
					Severity: "warning",
				},
				"mixed_responsibility": {
					Enabled:  true,
					Severity: "error",
				},
			},
		},
		"clean-strict": {
			Name:        "clean-strict",
			Description: "Valida dependencias estrictas entre dominio, aplicacion e infraestructura",
			Rules: map[string]RulePolicy{
				"domain_independence": {
					Enabled:  true,
					Severity: "error",
				},
				"app_depends_on_domain": {
					Enabled:  true,
					Severity: "error",
				},
				"infra_depends_on_app": {
					Enabled:  true,
					Severity: "error",
				},
				"ports_exist": {
					Enabled: false,
				},
				"mixed_responsibility": {
					Enabled:  true,
					Severity: "error",
				},
			},
		},
		"flex": {
			Name:        "flex",
			Description: "Permite variaciones y prioriza errores graves",
			Relaxed:     true,
			Rules: map[string]RulePolicy{
				"domain_independence": {
					Enabled:  true,
					Severity: "error",
				},
				"ports_exist": {
					Enabled:  true,
					Severity: "info",
				},
				"app_depends_on_domain": {
					Enabled:  true,
					Severity: "warning",
				},
				"infra_depends_on_app": {
					Enabled:  true,
					Severity: "info",
				},
				"mixed_responsibility": {
					Enabled: true,
					Options: map[string]any{
						"allow_analyzer_os": true,
					},
				},
			},
		},
	}
}
