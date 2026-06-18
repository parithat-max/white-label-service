package rest

import "go.uber.org/fx"

// Module invokes RegisterRoutes at startup so handlers are mounted before the
// listener accepts traffic.
func Module() fx.Option {
	return fx.Module("inbound-rest",
		fx.Invoke(RegisterRoutes),
	)
}