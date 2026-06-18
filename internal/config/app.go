package config

// AppConfig carries process-wide settings that don't belong to a specific
// adapter. The listen port is intentionally not named PORT — many platforms
// inject PORT for their own routing.
type AppConfig struct {
	Env  string `env:"APP_ENV" envDefault:"development"`
	Port int    `env:"HTTP_SERVER_PORT" envDefault:"8080"`
}