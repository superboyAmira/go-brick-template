package options

import "time"

// PostgresOptions holds the connection parameters for the master (RW) and slave
// (RO) postgres pools. DATABASE_URL is the master DSN; DATABASE_READ_URL is an
// optional replica DSN that falls back to the master when absent, so a local
// run needs only one postgres.
type PostgresOptions struct {
	URL             string        `env:"DATABASE_URL,required"`
	SlaveURL        string        `env:"DATABASE_READ_URL"`
	MaxConns        int32         `env:"POSTGRES_MAX_CONNS"         envDefault:"10"`
	MinConns        int32         `env:"POSTGRES_MIN_CONNS"         envDefault:"2"`
	MaxConnLifetime time.Duration `env:"POSTGRES_MAX_CONN_LIFETIME" envDefault:"1h"`
}

// GetMasterDNS returns the RW pool DSN.
func (o *PostgresOptions) GetMasterDNS() string { return o.URL }

// GetSlaveDNS returns the RO pool DSN, falling back to the master when no
// replica is configured.
func (o *PostgresOptions) GetSlaveDNS() string {
	if o.SlaveURL != "" {
		return o.SlaveURL
	}
	return o.URL
}

// HTTPOptions configures one HTTP listener. The env prefix is applied by the
// owner (HTTPServer: HTTP_ → HTTP_ADDR; AdminServer: ADMIN_HTTP_ →
// ADMIN_HTTP_ADDR/ADMIN_HTTP_TOKEN).
type HTTPOptions struct {
	Addr  string `env:"ADDR"`
	Token string `env:"TOKEN"` // optional gate for the admin endpoints
}
