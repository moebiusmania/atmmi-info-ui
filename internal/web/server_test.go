package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/moebiusmania/atmmi-info-ui/internal/data"
)

// Every inline script of the rendered page must be allowed by its CSP hash.
func TestCSPCoversInlineScripts(t *testing.T) {
	tmpl, hashes, err := parseTemplates(os.DirFS("../../templates"))
	if err != nil {
		t.Fatal(err)
	}
	p := newPageData(data.DashboardData{}, time.Now())
	p.RegisterSW = true
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, p); err != nil {
		t.Fatal(err)
	}
	csp := contentSecurityPolicy(hashes)
	scripts := inlineScript.FindAllStringSubmatch(buf.String(), -1)
	if len(scripts) != 3 {
		t.Fatalf("found %d inline scripts, want 3", len(scripts))
	}
	for _, m := range scripts {
		sum := sha256.Sum256([]byte(m[1]))
		if h := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"; !strings.Contains(csp, h) {
			t.Errorf("CSP %q does not allow script %.40q… (%s)", csp, m[1], h)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h, err := New(Options{
		Templates: os.DirFS("../../templates"),
		Assets:    os.DirFS("../../assets"),
		Static:    os.DirFS("../../static"),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/favicon.svg", "/missing"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		for _, name := range []string{"Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options",
			"Referrer-Policy", "Strict-Transport-Security"} {
			if rec.Header().Get(name) == "" {
				t.Errorf("%s: missing %s header", path, name)
			}
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
	if v := rec.Header().Get("Strict-Transport-Security"); v != "" {
		t.Errorf("HSTS sent over plain HTTP: %q", v)
	}
}

// The giromilano API answers 403, so /api/status is not wired up.
func TestGiromilanoStatusDisabled(t *testing.T) {
	h, err := New(Options{
		Templates: os.DirFS("../../templates"),
		Assets:    os.DirFS("../../assets"),
		Static:    os.DirFS("../../static"),
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("/api/status: status %d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/service", nil))
	if strings.Contains(rec.Body.String(), `"/api/status"`) {
		t.Errorf("/api/service still lists /api/status: %s", rec.Body)
	}
}
