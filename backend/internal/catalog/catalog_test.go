package catalog

import (
	"strings"
	"testing"

	"github.com/ieee-iff-campos/hub/internal/config"
)

func TestNewStoreLoadsCoreServicesAndChapters(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load() failed: %v", err)
	}

	store, err := NewStore(cfg)
	if err != nil {
		t.Fatalf("NewStore() failed: %v", err)
	}

	services := store.Services("", "", "")
	if len(services) < 5 {
		t.Fatalf("expected at least 5 services, got %d", len(services))
	}

	expectedHosts := map[string]string{
		"nuvem":         "nuvem.ieeeiffcampos.com.br",
		"webmail":       "mail.ieeeiffcampos.com.br",
		"conta":         "sso.ieeeiffcampos.com.br",
		"monitoramento": "monitoramento.ieeeiffcampos.com.br",
		"proxmox":       "admin.ieeeiffcampos.com.br",
	}

	for slug, wantHost := range expectedHosts {
		svc, html, err := store.ServiceBySlug(slug)
		if err != nil {
			t.Fatalf("ServiceBySlug(%q) failed: %v", slug, err)
		}
		if svc.Hostname != wantHost {
			t.Errorf("service %q hostname = %q, want %q", slug, svc.Hostname, wantHost)
		}
		if !svc.Configured {
			t.Errorf("service %q expected Configured=true", slug)
		}
		if strings.TrimSpace(html) == "" {
			t.Errorf("service %q expected non-empty rendered markdown", slug)
		}
	}

	chapters := store.Chapters()
	if len(chapters) != 4 {
		t.Fatalf("expected 4 chapters, got %d", len(chapters))
	}
}

func TestAccentInsensitiveSearch(t *testing.T) {
	cfg, _ := config.Load()
	store, err := NewStore(cfg)
	if err != nil {
		t.Fatalf("NewStore() failed: %v", err)
	}

	queries := []struct {
		q        string
		wantSlug string
	}{
		{"administracao", "/servicos/proxmox"},
		{"roundcube", "/servicos/webmail"},
		{"grafana", "/servicos/monitoramento"},
		{"lldap", "/servicos/conta"},
		{"kaynan", "/capitulos/cs"},
	}

	for _, tc := range queries {
		hits := store.Search(tc.q, "")
		found := false
		for _, h := range hits {
			if h.Route == tc.wantSlug {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Search(%q) did not return route %q", tc.q, tc.wantSlug)
		}
	}
}

func TestMarkdownSanitizationStripsUnsafeHTML(t *testing.T) {
	r := newMarkdownRenderer()
	unsafe := []byte("# Title\n\n<script>alert(1)</script>\n\n[Click](javascript:alert(2))\n\nSafe text.")
	out, err := r.renderBytes(unsafe)
	if err != nil {
		t.Fatalf("renderBytes failed: %v", err)
	}
	if strings.Contains(out, "<script") || strings.Contains(out, "javascript:") {
		t.Fatalf("rendered HTML contains unsafe content: %s", out)
	}
	if !strings.Contains(out, "Safe text.") {
		t.Fatalf("rendered HTML missing safe text: %s", out)
	}
}
