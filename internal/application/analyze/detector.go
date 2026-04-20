package analyze

import "strings"

func detectLayer(name string) string {
	name = strings.ToLower(name)

	for key, layer := range layerMap {
		if strings.Contains(name, key) {
			return layer
		}
	}
	return "unknown"
}

func detectArchitecture(score ArchScore) (string, []ArchitectureCandidate) {
	candidates := detectArchitectureCandidates(score)
	if len(candidates) == 0 {
		return "Arquitectura no identificada", nil
	}

	best := candidates[0]
	if best.Score < 4 {
		return "Arquitectura no identificada", candidates
	}

	return best.Name, candidates
}

func detectArchitectureCandidates(score ArchScore) []ArchitectureCandidate {
	var candidates []ArchitectureCandidate

	hexScore := 0
	hexReason := []string{}
	if score.HasPorts {
		hexScore += 3
		hexReason = append(hexReason, "Se detectan puertos/contratos")
	}
	if score.HasAdapters {
		hexScore += 2
		hexReason = append(hexReason, "Se detectan adapters")
	}
	if score.HasDomain {
		hexScore += 2
		hexReason = append(hexReason, "Se detecta capa de dominio")
	}
	if score.HasApplication {
		hexScore += 1
		hexReason = append(hexReason, "Se detecta capa de aplicacion")
	}
	if score.DomainIndependent {
		hexScore += 1
		hexReason = append(hexReason, "Dominio sin dependencias externas")
	}
	if score.InfraDependsOnApp {
		hexScore += 1
		hexReason = append(hexReason, "Infraestructura depende de aplicacion")
	}
	if score.HasPorts && score.HasAdapters {
		hexScore += 1
		hexReason = append(hexReason, "Puertos y adapters presentes simultaneamente")
	}
	candidates = append(candidates, ArchitectureCandidate{
		Name:       "Arquitectura Hexagonal (Ports & Adapters)",
		Score:      clampArchScore(hexScore),
		Confidence: archConfidence(hexScore),
		Rationale:  hexReason,
	})

	cleanScore := 0
	cleanReason := []string{}
	if score.HasDomain {
		cleanScore += 3
		cleanReason = append(cleanReason, "Se detecta capa de dominio")
	}
	if score.HasApplication {
		cleanScore += 3
		cleanReason = append(cleanReason, "Se detecta capa de aplicacion")
	}
	if score.HasInfrastructure {
		cleanScore += 2
		cleanReason = append(cleanReason, "Se detecta infraestructura")
	}
	if score.AppDependsOnDomain {
		cleanScore += 1
		cleanReason = append(cleanReason, "Aplicacion depende de dominio")
	}
	if score.DomainIndependent {
		cleanScore += 1
		cleanReason = append(cleanReason, "Dominio independiente")
	}
	if score.HasPorts {
		cleanScore -= 1
		cleanReason = append(cleanReason, "Presencia de puertos explicitos favorece patrones no estrictamente clean")
	}
	candidates = append(candidates, ArchitectureCandidate{
		Name:       "Arquitectura Clean (por capas)",
		Score:      clampArchScore(cleanScore),
		Confidence: archConfidence(cleanScore),
		Rationale:  cleanReason,
	})

	layeredScore := 0
	layeredReason := []string{}
	if score.HasApplication {
		layeredScore += 3
		layeredReason = append(layeredReason, "Se detecta aplicacion")
	}
	if score.HasInfrastructure {
		layeredScore += 3
		layeredReason = append(layeredReason, "Se detecta infraestructura")
	}
	if score.InfraDependsOnApp {
		layeredScore += 2
		layeredReason = append(layeredReason, "Infraestructura apunta a aplicacion")
	}
	if score.HasDomain {
		layeredScore += 1
		layeredReason = append(layeredReason, "Se detecta dominio")
	}
	if score.DomainIndependent {
		layeredScore += 1
		layeredReason = append(layeredReason, "Dominio desacoplado")
	}
	if score.HasPorts {
		layeredScore -= 2
		layeredReason = append(layeredReason, "Puertos explicitos reducen afinidad con layered tradicional")
	}
	candidates = append(candidates, ArchitectureCandidate{
		Name:       "Arquitectura en capas",
		Score:      clampArchScore(layeredScore),
		Confidence: archConfidence(layeredScore),
		Rationale:  layeredReason,
	})

	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[j].Score > candidates[i].Score {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	return candidates
}

func archConfidence(score int) string {
	if score >= 8 {
		return "alta"
	}
	if score >= 5 {
		return "media"
	}
	return "baja"
}

func clampArchScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 10 {
		return 10
	}
	return score
}
