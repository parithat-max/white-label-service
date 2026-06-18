package postgres

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/rs/zerolog"
	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"git.robodev.co/white-label/white-label-service/internal/config"
)

// Params collects the fx dependencies the postgres provider needs.
type Params struct {
	fx.In
	Lifecycle fx.Lifecycle
	Config    *config.DBConfig
	Logger    zerolog.Logger
}

// Provide opens the gorm DB connection and wires its lifecycle into fx so the
// pool is pinged on startup and closed on shutdown. Repositories live in
// internal/adapter/outbound/postgres and depend on *gorm.DB from here.
func Provide(p Params) (*gorm.DB, error) {
	dsn, err := ApplySearchPath(p.Config.URL, p.Config.Schema)
	if err != nil {
		return nil, fmt.Errorf("apply DB_SCHEMA: %w", err)
	}

	gormDB, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Warn)},
	)
	if err != nil {
		return nil, fmt.Errorf("open gorm: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(p.Config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(p.Config.MaxIdleConns)

	host := dbHost(p.Config.URL)
	p.Logger.Info().
		Str("host", host).
		Str("schema", p.Config.Schema).
		Int("max_open_conns", p.Config.MaxOpenConns).
		Int("max_idle_conns", p.Config.MaxIdleConns).
		Msg("postgres connection pool configured")

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			p.Logger.Info().Str("host", host).Msg("pinging postgres")
			if err := sqlDB.PingContext(ctx); err != nil {
				return err
			}
			p.Logger.Info().Str("host", host).Msg("postgres reachable")
			return nil
		},
		OnStop: func(_ context.Context) error {
			p.Logger.Info().Msg("closing postgres pool")
			return sqlDB.Close()
		},
	})

	return gormDB, nil
}

// dbHost extracts host:port from a postgres DSN without exposing credentials.
func dbHost(dsn string) string {
	if u, err := url.Parse(dsn); err == nil {
		return u.Host
	}
	return "unknown"
}

// ApplySearchPath sets search_path on the DSN to the configured schema.
// Empty schema returns the DSN unchanged. Each comma-separated part is
// validated as a simple identifier to prevent DSN injection.
func ApplySearchPath(dsn, schema string) (string, error) {
	schema = strings.TrimSpace(schema)
	if schema == "" {
		return dsn, nil
	}
	for _, part := range strings.Split(schema, ",") {
		if !isSimpleIdent(strings.TrimSpace(part)) {
			return "", fmt.Errorf("invalid schema name %q", part)
		}
	}

	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", fmt.Errorf("parse dsn: %w", err)
		}
		q := u.Query()
		q.Set("search_path", schema)
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	return dsn + " search_path=" + schema, nil
}

func isSimpleIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Module provides only the *gorm.DB connection — repositories are wired in
// container/outbound_adapter.go.
func Module() fx.Option {
	return fx.Module("infra-postgres",
		fx.Provide(Provide),
	)
}