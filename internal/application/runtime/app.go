package runtime

import (
	"context"
	"fmt"
	"log/slog"
)

type Info struct {
	Name    string
	Version string
}

type Module interface {
	Init(ctx context.Context, info Info) error
	Run(ctx context.Context, c *Closer) error
}

type Application struct {
	name    string
	version string
	modules []Module
}

func New(name string) *Application {
	return &Application{name: name, version: "0.1.0"}
}

func (a *Application) WithModule(m Module) *Application {
	a.modules = append(a.modules, m)
	return a
}

func (a *Application) Build(ctx context.Context) error {
	info := Info{Name: a.name, Version: a.version}
	for i, m := range a.modules {
		if err := m.Init(ctx, info); err != nil {
			return fmt.Errorf("init module %d: %w", i, err)
		}
	}
	return nil
}

// Run starts every module and blocks until ctx is cancelled. A module that
// fails to start (e.g. its HTTP listener cannot bind) fails startup now instead
// of leaving the process idle with no route to report the error.
func (a *Application) Run(ctx context.Context, c *Closer) error {
	for i, m := range a.modules {
		if err := m.Run(ctx, c); err != nil {
			return fmt.Errorf("run module %d (%T): %w", i, m, err)
		}
	}
	slog.Info("application running", "name", a.name, "modules", len(a.modules))
	<-ctx.Done()
	slog.Info("shutting down", "name", a.name)
	return nil
}
