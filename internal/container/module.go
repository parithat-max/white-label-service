package container

import (
	"go.uber.org/fx"
)

// API composes the cmd/api binary: full hexagonal stack + HTTP inbound.
func API() fx.Option {
	return fx.Options(
		Infrastructure(),
		OutboundAdapter(),
		Application(),
		InboundAdapter(),
	)
}