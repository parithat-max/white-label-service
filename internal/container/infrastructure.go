package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/config"
	"git.robodev.co/white-label/white-label-service/internal/infrastructure/log"
	"git.robodev.co/white-label/white-label-service/internal/infrastructure/postgres"
)

// Infrastructure provides config, logger, and the postgres connection pool.
// Fiber lives separately so a future worker binary can reuse this without
// constructing an HTTP server it never serves.
func Infrastructure() fx.Option {
	return fx.Options(
		config.Module(),
		log.Module(),
		postgres.Module(),
	)
}