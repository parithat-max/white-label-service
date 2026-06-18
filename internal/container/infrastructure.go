package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/config"
	"git.robodev.co/white-label/white-label-service/internal/infrastructure/log"
)

// Infrastructure provides config and the service-wide logger. Fiber lives
// separately inside the inbound REST composition.
func Infrastructure() fx.Option {
	return fx.Options(
		config.Module(),
		log.Module(),
	)
}