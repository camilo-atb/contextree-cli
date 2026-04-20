package output

import "contextree/internal/application/config"

type ConfigLoader interface {
	Load(path string) (config.Config, error)
}
