package adminhttp

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net"
	"strings"

	"github.com/go-brick-template/go-brick-template/internal/api/swagger"
	"github.com/go-brick-template/go-brick-template/internal/application/runtime"
	"github.com/go-brick-template/go-brick-template/internal/config/options"
	"github.com/go-brick-template/go-brick-template/module/postgres"
	"github.com/gofiber/fiber/v3"
)

type Module struct {
	cfg *options.HTTPOptions
	pg  *postgres.DB
	app *fiber.App
}

// statusKey is the JSON field shared by the ops responses.
const statusKey = "status"

func New(cfg *options.HTTPOptions, pg *postgres.DB) *Module {
	return &Module{cfg: cfg, pg: pg}
}

func (m *Module) Init(_ context.Context, _ runtime.Info) error {
	if m.cfg == nil {
		return nil
	}
	m.app = fiber.New(fiber.Config{})
	swagger.RegisterAdmin(m.app)
	m.app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{statusKey: "ok"})
	})
	adminToken := m.cfg.Token
	protected := m.app.Group("", adminTokenMiddleware(adminToken))
	protected.Get("/ready", func(c fiber.Ctx) error {
		if err := postgres.Ping(c.Context(), m.pg); err != nil {
			// Log the real error but return a generic body: /ready must not leak
			// DB connection details to a caller that failed (or skipped) auth.
			slog.Error("postgres readiness check failed", "error", err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				statusKey: "not_ready",
				"error":   "service unavailable",
			})
		}
		return c.JSON(fiber.Map{statusKey: "ready"})
	})
	protected.Get("/metrics", func(c fiber.Ctx) error {
		return c.SendString("# go-brick-template metrics placeholder\n")
	})
	return nil
}

func adminTokenMiddleware(token string) fiber.Handler {
	if token == "" {
		return func(c fiber.Ctx) error { return c.Next() }
	}
	return func(c fiber.Ctx) error {
		// Compare in constant time to avoid leaking token validity byte-by-byte
		// over the network for a secret that gates /ready and /metrics.
		if authEquals(token, c.Get("Authorization"), "Bearer ") ||
			authEquals(token, c.Get("X-Admin-Token"), "") {
			return c.Next()
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
}

// authEquals compares the token conveyed by header (stripped of the given
// prefix, e.g. "Bearer ") against expect in constant time after length equality.
func authEquals(expect, header, prefix string) bool {
	have, ok := strings.CutPrefix(header, prefix)
	if !ok || len(have) != len(expect) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(have), []byte(expect)) == 1
}

func (m *Module) Run(ctx context.Context, c *runtime.Closer) error {
	if m.app == nil || m.cfg == nil {
		return nil
	}
	addr := m.cfg.Addr
	// Bind synchronously: a busy admin port must fail startup with a clear
	// error instead of a silent listener goroutine that dies unnoticed.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	go func() {
		slog.Info("admin http listening", "addr", addr)
		if err := m.app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			slog.Error("admin http stopped", "error", err)
		}
	}()
	c.Add("admin_http", func(cctx context.Context) error {
		if m.app == nil {
			return nil
		}
		return m.app.ShutdownWithContext(cctx)
	})
	return nil
}
