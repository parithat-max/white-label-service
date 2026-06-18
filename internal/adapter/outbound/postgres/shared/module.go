package shared

import "go.uber.org/fx"

// Module provides nothing of its own at the moment — kept as a placeholder
// so the outbound composition can grow cross-cutting helpers (e.g. a
// retrying `not-found-or` mapper, audit log writer) without restructuring
// the container.
func Module() fx.Option {
	return fx.Module("postgres-shared")
}