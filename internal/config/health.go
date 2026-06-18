package config

// HealthConfig configures the probe HTTP server reserved for future background
// binaries. The current cmd/api binary serves its own /healthcheck via Fiber
// on HTTP_SERVER_PORT, so this struct is read by neither binary today — it is
// kept so future workers can be added without re-introducing the env contract.
type HealthConfig struct {
	ListenAddr string `env:"HEALTH_LISTEN_ADDR" envDefault:":8081"`
}