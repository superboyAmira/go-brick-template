package http

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/go-brick-template/go-brick-template/internal/api/handlers"
	"github.com/go-brick-template/go-brick-template/internal/application/runtime"
	"github.com/go-brick-template/go-brick-template/internal/config"
	"github.com/go-brick-template/go-brick-template/internal/config/options"
	"github.com/go-brick-template/go-brick-template/internal/registry"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

type Module struct {
	cfg *options.HTTPOptions
	app *fiber.App
}

func New(cfg *options.HTTPOptions) *Module {
	return &Module{cfg: cfg}
}

func (m *Module) Init(_ context.Context, _ runtime.Info) error {
	if m.cfg == nil {
		return nil
	}
	m.app = fiber.New(fiber.Config{
		BodyLimit: 32 * 1024 * 1024,
	})
	m.app.Use(recover.New())
	return nil
}

func (m *Module) MountRoutes(cfg *config.Config, reg *registry.Registry) {
	if m.app == nil || reg == nil {
		return
	}
	handlers.Register(m.app, cfg, reg)
}

func (m *Module) Run(ctx context.Context, c *runtime.Closer) error {
	if m.app == nil || m.cfg == nil {
		return nil
	}
	addr := m.cfg.Addr
	// Bind the listener synchronously so a busy port fails startup now instead
	// of leaving the process idle forever with no route to report the error.
	// ListenConfig keeps the bind context-aware and satisfies noctx.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	go func() {
		slog.Info("http listening", "addr", addr)
		if err := m.app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			slog.Error("http server stopped", "error", err)
		}
	}()
	c.Add("http", func(cctx context.Context) error {
		if m.app == nil {
			return nil
		}
		return m.app.ShutdownWithContext(cctx)
	})
	return nil
}
