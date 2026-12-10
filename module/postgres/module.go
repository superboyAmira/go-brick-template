package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-brick-template/go-brick-template/internal/application/runtime"
	"github.com/go-brick-template/go-brick-template/internal/config/options"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrModuleIsNotInitialized = errors.New("postgres module is not initialized")

type DB struct {
	master *pgxpool.Pool
	slave  *pgxpool.Pool
}

// Write and Read return the master (RW) and slave (RO) pools respectively. The
// context is accepted for interface compatibility only; it is not bound to the
// returned pool — callers must pass their own ctx to pool.Query/Acquire.
func (db *DB) Write(_ context.Context) *pgxpool.Pool { return db.master }
func (db *DB) Read(_ context.Context) *pgxpool.Pool  { return db.slave }

type Module struct {
	db *DB
}

func New(ctx context.Context, opts *options.PostgresOptions) (*Module, error) {
	if opts == nil {
		return nil, ErrModuleIsNotInitialized
	}
	db, err := openPools(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &Module{db: db}, nil
}

// NewFromPools builds a DB from already-created pools (same pool for master and
// slave). It is used by test infrastructure to wrap a testcontainers-managed
// connection pool without opening a second one.
func NewFromPools(master, slave *pgxpool.Pool) *DB {
	return &DB{master: master, slave: slave}
}

func (m *Module) Init(_ context.Context, _ runtime.Info) error {
	return nil
}

// close releases the underlying pools. It is safe when the DB was built via
// NewFromPools with nil pools (nil master/slave are skipped) or with the same
// pool for master and slave (the slave is not closed twice).
func (m *Module) close() error {
	if m.db == nil {
		return nil
	}
	if m.db.master != nil {
		m.db.master.Close()
	}
	if m.db.slave != nil && m.db.slave != m.db.master {
		m.db.slave.Close()
	}
	return nil
}

// Close releases the underlying pools. Run is wired to it via the Closer; the
// application also calls it directly on a failed startup (before Run) so
// acquired pools are not leaked.
func (m *Module) Close() error { return m.close() }

func (m *Module) Run(_ context.Context, c *runtime.Closer) error {
	c.Add("postgres", func(_ context.Context) error {
		return m.close()
	})
	return nil
}

func (m *Module) DB() *DB { return m.db }

func openPools(ctx context.Context, opts *options.PostgresOptions) (*DB, error) {
	master, err := openPool(ctx, opts.GetMasterDNS(), opts)
	if err != nil {
		return nil, fmt.Errorf("open master pool: %w", err)
	}
	slave, err := openPool(ctx, opts.GetSlaveDNS(), opts)
	if err != nil {
		master.Close()
		return nil, fmt.Errorf("open slave pool: %w", err)
	}
	return &DB{master: master, slave: slave}, nil
}

func openPool(ctx context.Context, dsn string, opts *options.PostgresOptions) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse postgres url: %w", err)
	}
	poolCfg.MaxConns = opts.MaxConns
	poolCfg.MinConns = opts.MinConns
	poolCfg.MaxConnLifetime = opts.MaxConnLifetime

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return pool, nil
}

// Ping verifies both the master and slave pools so /ready reflects the health
// of the read path too, not just writes. Nil pools (e.g. a DB built via
// NewFromPools(nil, ...)) are skipped rather than panicking.
func Ping(ctx context.Context, db *DB) error {
	if db == nil {
		return ErrModuleIsNotInitialized
	}
	var errs []error
	if db.master != nil {
		if err := db.master.Ping(ctx); err != nil {
			errs = append(errs, fmt.Errorf("master: %w", err))
		}
	}
	if db.slave != nil {
		if err := db.slave.Ping(ctx); err != nil {
			errs = append(errs, fmt.Errorf("slave: %w", err))
		}
	}
	return errors.Join(errs...)
}
