package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ieee-iff-campos/hub/internal/auth"
	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/store"
)

type mockAuthenticator struct{}

func (m mockAuthenticator) Authenticate(_ context.Context, username, password string) (auth.Identity, error) {
	if username == "admin" && password == "secret" {
		return auth.Identity{Username: "admin", DisplayName: "Admin IEEE", Email: "admin@ieeeiffcampos.com.br"}, nil
	}
	if username == "member" && password == "secret" {
		return auth.Identity{}, auth.ErrNotAuthorized
	}
	return auth.Identity{}, auth.ErrInvalidCredentials
}

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte("<!doctype html><html><body>HUB</body></html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmpDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "assets", "app.js"), []byte("console.log('ok')"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.StaticDir = tmpDir
	cfg.DBPath = filepath.Join(tmpDir, "hub.db")
	cfg.CookieSecure = false

	st, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	return NewRouter(cfg, st, mockAuthenticator{})
}

func TestHealthAndSecurityHeaders(t *testing.T) {
	r := setupTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d, want 200", w.Code)
	}
	if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := w.Header().Get("Content-Security-Policy"); got == "" {
		t.Errorf("expected Content-Security-Policy header")
	}
}

func TestBootstrapContainsFiveServicesAndFourChapters(t *testing.T) {
	r := setupTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bootstrap", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/bootstrap = %d, want 200", w.Code)
	}

	var payload struct {
		Services []store.Service `json:"services"`
		Chapters []store.Chapter `json:"chapters"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(payload.Services) < 5 {
		t.Fatalf("expected >= 5 services, got %d", len(payload.Services))
	}
	if len(payload.Chapters) != 4 {
		t.Fatalf("expected 4 chapters, got %d", len(payload.Chapters))
	}
}

func TestServiceRedirects(t *testing.T) {
	r := setupTestRouter(t)

	cases := []struct {
		path string
		want string
	}{
		{"/acessar/nuvem", "https://nuvem.ieeeiffcampos.com.br"},
		{"/acessar/conta", "https://sso.ieeeiffcampos.com.br"},
		{"/acessar/webmail", "https://mail.ieeeiffcampos.com.br"},
		{"/acessar/proxmox", "https://admin.ieeeiffcampos.com.br"},
		{"/acessar/monitoramento", "https://monitoramento.ieeeiffcampos.com.br"},
		{"/minha-conta", "https://sso.ieeeiffcampos.com.br"},
		{"/projetos/antigo", "/servicos/repositorios"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusFound {
			t.Errorf("%s status = %d, want 302", tc.path, w.Code)
			continue
		}
		if got := w.Header().Get("Location"); got != tc.want {
			t.Errorf("%s Location = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestAdminAuthCSRFAndLiveCRUD(t *testing.T) {
	r := setupTestRouter(t)

	// 1. Unauthenticated /me returns 401
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/me", nil)
	meW := httptest.NewRecorder()
	r.ServeHTTP(meW, meReq)
	if meW.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/admin/me = %d, want 401", meW.Code)
	}

	// 2. Non-admin returns 403
	nonAdminReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(`{"username":"member","password":"secret"}`))
	nonAdminReq.Header.Set("Content-Type", "application/json")
	nonAdminW := httptest.NewRecorder()
	r.ServeHTTP(nonAdminW, nonAdminReq)
	if nonAdminW.Code != http.StatusForbidden {
		t.Fatalf("non-admin login = %d, want 403", nonAdminW.Code)
	}

	// 3. Valid admin login returns 200 + cookie + csrfToken
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/login", strings.NewReader(`{"username":"admin","password":"secret"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	r.ServeHTTP(loginW, loginReq)
	if loginW.Code != http.StatusOK {
		t.Fatalf("admin login = %d, want 200 (%s)", loginW.Code, loginW.Body.String())
	}

	var loginBody struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(loginW.Body.Bytes(), &loginBody); err != nil {
		t.Fatal(err)
	}
	cookies := loginW.Result().Cookies()
	if len(cookies) == 0 || loginBody.CSRFToken == "" {
		t.Fatalf("expected session cookie and csrfToken")
	}
	sessionCookie := cookies[0]

	// 4. POST without CSRF token returns 403
	noCSRFReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/services", strings.NewReader(`{"slug":"xplore","title":"Xplore","summary":"Artigos"}`))
	noCSRFReq.AddCookie(sessionCookie)
	noCSRFReq.Header.Set("Content-Type", "application/json")
	noCSRFW := httptest.NewRecorder()
	r.ServeHTTP(noCSRFW, noCSRFReq)
	if noCSRFW.Code != http.StatusForbidden {
		t.Fatalf("POST without CSRF = %d, want 403", noCSRFW.Code)
	}

	// 5. Create service with valid CSRF token -> 201 and immediately available in /acessar/xplore
	payload := `{"slug":"xplore","title":"IEEE Xplore","summary":"Biblioteca digital","category":"Pesquisa","group":"membros","icon":"docs","state":"Ativo","stateTone":"active","access":"Público","targetUrl":"https://ieeexplore.ieee.org","visible":true}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/services", bytes.NewBufferString(payload))
	createReq.AddCookie(sessionCookie)
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("X-CSRF-Token", loginBody.CSRFToken)
	createW := httptest.NewRecorder()
	r.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/admin/services = %d, want 201 (%s)", createW.Code, createW.Body.String())
	}

	redirReq := httptest.NewRequest(http.MethodGet, "/acessar/xplore", nil)
	redirW := httptest.NewRecorder()
	r.ServeHTTP(redirW, redirReq)
	if redirW.Code != http.StatusFound || redirW.Header().Get("Location") != "https://ieeexplore.ieee.org" {
		t.Errorf("GET /acessar/xplore = %d (%q)", redirW.Code, redirW.Header().Get("Location"))
	}

	// 6. Preview markdown sanitizes XSS
	prevReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/preview-markdown", strings.NewReader(`{"markdown":"## Olá\n<script>alert(1)</script>"}`))
	prevReq.AddCookie(sessionCookie)
	prevReq.Header.Set("Content-Type", "application/json")
	prevReq.Header.Set("X-CSRF-Token", loginBody.CSRFToken)
	prevW := httptest.NewRecorder()
	r.ServeHTTP(prevW, prevReq)
	if prevW.Code != http.StatusOK || strings.Contains(prevW.Body.String(), "<script") {
		t.Errorf("unexpected markdown preview response: %d %s", prevW.Code, prevW.Body.String())
	}

	// 7. Logout invalidates session
	outReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", nil)
	outReq.AddCookie(sessionCookie)
	outReq.Header.Set("X-CSRF-Token", loginBody.CSRFToken)
	outW := httptest.NewRecorder()
	r.ServeHTTP(outW, outReq)
	if outW.Code != http.StatusOK {
		t.Fatalf("logout = %d, want 200", outW.Code)
	}

	meAfterReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/me", nil)
	meAfterReq.AddCookie(sessionCookie)
	meAfterW := httptest.NewRecorder()
	r.ServeHTTP(meAfterW, meAfterReq)
	if meAfterW.Code != http.StatusUnauthorized {
		t.Errorf("GET /me after logout = %d, want 401", meAfterW.Code)
	}
}

func TestUnknownAPIRouteAndSPAFallback(t *testing.T) {
	r := setupTestRouter(t)

	apiReq := httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil)
	apiW := httptest.NewRecorder()
	r.ServeHTTP(apiW, apiReq)
	if apiW.Code != http.StatusNotFound {
		t.Errorf("GET /api/v1/nope = %d, want 404", apiW.Code)
	}

	spaReq := httptest.NewRequest(http.MethodGet, "/servicos/nuvem", nil)
	spaW := httptest.NewRecorder()
	r.ServeHTTP(spaW, spaReq)
	if spaW.Code != http.StatusOK {
		t.Errorf("GET /servicos/nuvem SPA fallback = %d, want 200", spaW.Code)
	}

	assetReq := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	assetW := httptest.NewRecorder()
	r.ServeHTTP(assetW, assetReq)
	if assetW.Code != http.StatusOK {
		t.Errorf("GET /assets/app.js = %d, want 200", assetW.Code)
	}
}
