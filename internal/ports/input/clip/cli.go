package clip

import "contextree/internal/application/config"

type CLI interface {
	GetConfig() config.Config
}
