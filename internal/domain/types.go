package domain

type LayerType string

const (
	DomainLayer LayerType = "domain"
	AppLayer    LayerType = "application"
	InfraLayer  LayerType = "infrastructure"
) // * Enum
