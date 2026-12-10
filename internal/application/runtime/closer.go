package runtime

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// CloseFunc is a single teardown step registered by a module. It receives the
// derived shutdown context so long-running closers (e.g. closing an HTTP server
// with a timeout) can bound their work.
type CloseFunc func(ctx context.Context) error

type Closer struct {
	mu    sync.Mutex
	funcs []namedFunc
}

type namedFunc struct {
	name string
	fn   CloseFunc
}

func NewCloser() *Closer {
	return &Closer{}
}

func (c *Closer) Add(name string, fn CloseFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.funcs = append(c.funcs, namedFunc{name: name, fn: fn})
}

// Close closes all registered components under a bounded shutdown context.
func (c *Closer) Close() error {
	return c.CloseContext(context.Background())
}

// CloseContext runs the registered closers in reverse registration order under
// a derived 30s timeout context and joins every error, so one failing closer
// does not mask the others and a hung closer cannot block shutdown forever.
func (c *Closer) CloseContext(ctx context.Context) error {
	c.mu.Lock()
	funcs := make([]namedFunc, len(c.funcs))
	copy(funcs, c.funcs)
	c.mu.Unlock()

	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var errs []error
	for i := len(funcs) - 1; i >= 0; i-- {
		nf := funcs[i]
		if err := nf.fn(shutdownCtx); err != nil {
			slog.Warn("close failed", "component", nf.name, "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
