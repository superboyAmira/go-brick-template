package application

import (
	"context"

	"github.com/go-brick-template/go-brick-template/internal/application/runtime"
	"github.com/go-brick-template/go-brick-template/internal/config"
	adminhttp "github.com/go-brick-template/go-brick-template/module/admin_http"
	httpmod "github.com/go-brick-template/go-brick-template/module/http"
	"github.com/go-brick-template/go-brick-template/module/postgres"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Resources acquired on the path to an initialized app are closed on any
	// failure below so a partial startup does not leak postgres pools.
	pgMod, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return err
	}

	reg := wireBricks(pgMod.DB())
	httpMod := httpmod.New(cfg.HTTPServer)
	adminMod := adminhttp.New(cfg.AdminServer, pgMod.DB())

	app := runtime.New("go-brick-template").
		WithModule(pgMod).
		WithModule(httpMod).
		WithModule(adminMod)

	if err := app.Build(ctx); err != nil {
		_ = pgMod.Close()
		return err
	}

	httpMod.MountRoutes(cfg, reg)

	c := runtime.NewCloser()
	if err := app.Run(ctx, c); err != nil {
		// app.Run registers module closers as it goes; on a run error (e.g. an
		// HTTP bind failing) close whatever was registered under a short
		// timeout. The postgres closer is among them, so the pools are released.
		_ = c.Close()
		return err
	}
	return c.Close()
}
