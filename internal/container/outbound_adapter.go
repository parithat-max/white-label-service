package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/adapter/outbound/postgres/shared"
	"git.robodev.co/white-label/white-label-service/internal/adapter/outbound/postgres/user"
)

// OutboundAdapter composes every driven adapter: persistence + future
// outbound clients (e.g. an ekyc or notification service).
func OutboundAdapter() fx.Option {
	return fx.Options(
		shared.Module(), // TxManager (placeholder for cross-cutting helpers)
		user.Module(),   // UserRepository
	)
}