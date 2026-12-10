package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/go-brick-template/go-brick-template/internal/config/options"
)

// Config is the complete runtime configuration of the service, parsed from the
// environment (fail-fast: a missing or unparsable required variable is a
// startup error, not a silent fallback).
type Config struct {
	Postgres    *options.PostgresOptions `env:",init"`
	HTTPServer  *options.HTTPOptions     `env:",init" envPrefix:"HTTP_"`
	AdminServer *options.HTTPOptions     `env:",init" envPrefix:"ADMIN_HTTP_"`
}

// Load parses the configuration from the environment. The public listener
// defaults to :8080 and the admin listener to 0.0.0.0:9090 when their ADDR is
// unset.
func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	if cfg.HTTPServer.Addr == "" {
		cfg.HTTPServer.Addr = ":8080"
	}
	if cfg.AdminServer.Addr == "" {
		cfg.AdminServer.Addr = "0.0.0.0:9090"
	}
	return cfg, nil
}
