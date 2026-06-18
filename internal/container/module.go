package container

import (
	"go.uber.org/fx"
)

// API composes the cmd/api binary: infrastructure + the HTTP inbound adapter.
// Domain / application / outbound adapters are added here as new features ship.
func API() fx.Option {
	return fx.Options(
		Infrastructure(),
		InboundAdapter(),
	)
}