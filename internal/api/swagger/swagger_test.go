package swagger

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestEmbeddedOpenAPIMatchesContract(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	srcPath := filepath.Join(root, "docs", "contracts", "openapi.yaml")
	src, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatalf("read contract: %v (run from module root)", err)
	}
	if len(openAPIYAML) == 0 {
		t.Fatal("embedded openapi is empty — run: make swagger-gen")
	}
	if !bytes.Equal(src, openAPIYAML) {
		t.Fatalf("embedded openapi out of sync with %s — run: make swagger-gen", srcPath)
	}
}

func TestAdminEmbeddedOpenAPIMatchesContract(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	srcPath := filepath.Join(root, "docs", "contracts", "admin-openapi.yaml")
	src, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatalf("read contract: %v (run from module root)", err)
	}
	if len(adminOpenAPIYAML) == 0 {
		t.Fatal("embedded admin openapi is empty — run: make swagger-gen")
	}
	if !bytes.Equal(src, adminOpenAPIYAML) {
		t.Fatalf("embedded admin openapi out of sync with %s — run: make swagger-gen", srcPath)
	}
}

// absoluteSpecURL matches a spec URL rooted at the server origin, e.g.
// url: "/openapi.yaml". Behind an ingress that strips a path prefix such a URL
// leaves the prefix and Swagger UI receives a non-YAML page ("does not specify
// a valid version field"), so both pages must derive the spec URL from
// window.location.pathname instead.
var absoluteSpecURL = regexp.MustCompile(`url:\s*"/`)

func TestSwaggerPagesDeriveSpecURLFromLocation(t *testing.T) {
	for _, tc := range []struct {
		name string
		page []byte
	}{
		{name: "public", page: indexHTML},
		{name: "admin", page: adminIndexHTML},
	} {
		t.Run(tc.name, func(t *testing.T) {
			html := string(tc.page)
			if !bytes.Contains(tc.page, []byte("window.location.pathname")) {
				t.Fatal("page does not derive the spec URL from the current path")
			}
			if absoluteSpecURL.MatchString(html) {
				t.Fatal("page loads the spec from the server root; an ingress prefix breaks it")
			}
		})
	}
}

// TestSwaggerTrailingSlashServesPage pins the /swagger/ behaviour: fiber's
// non-strict routing matches it to /swagger, so the UI page is served directly
// and no absolute redirect can drop an ingress prefix.
func TestSwaggerTrailingSlashServesPage(t *testing.T) {
	app := fiber.New()
	Register(app)

	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet, "http://example.test/swagger/", http.NoBody,
	)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if !bytes.Contains(body, []byte("window.location.pathname")) {
		t.Fatal("/swagger/ did not serve the Swagger UI page")
	}
}

func TestSwaggerPagesServed(t *testing.T) {
	app := fiber.New()
	Register(app)

	for _, path := range []string{"/swagger", "/openapi.yaml"} {
		req, err := http.NewRequestWithContext(
			context.Background(), http.MethodGet, "http://example.test"+path, http.NoBody,
		)
		if err != nil {
			t.Fatalf("build request: %v", err)
		}
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, resp.StatusCode)
		}
		if len(body) == 0 {
			t.Fatalf("GET %s returned an empty body", path)
		}
		if path == "/openapi.yaml" && !bytes.HasPrefix(body, []byte("openapi:")) {
			t.Fatalf("GET %s body does not start with the openapi version field", path)
		}
	}
}
