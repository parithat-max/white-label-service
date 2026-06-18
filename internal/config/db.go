package config

// DBConfig drives the postgres infrastructure provider. Fields resolve to
// DB_URL, DB_SCHEMA, DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS.
type DBConfig struct {
	URL          string `env:"URL" envDefault:"postgres://admin:***@localhost:5432/white_label?sslmode=disable"`
	Schema       string `env:"SCHEMA" envDefault:"public"`
	MaxOpenConns int    `env:"MAX_OPEN_CONNS" envDefault:"25"`
	MaxIdleConns int    `env:"MAX_IDLE_CONNS" envDefault:"5"`
}