package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ieee-iff-campos/hub/internal/config"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	cfg.DBPath = filepath.Join(t.TempDir(), "hub.db")

	st, err := Open(cfg)
	if err != nil {
		t.Fatalf("store.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestAutoSeedAndPublicReads(t *testing.T) {
	st := openTestStore(t)

	svcs, err := st.Services("", "", "", false)
	if err != nil {
		t.Fatalf("Services failed: %v", err)
	}
	if len(svcs) < 5 {
		t.Fatalf("expected >= 5 seeded services, got %d", len(svcs))
	}

	docs, err := st.Documents("", "", false)
	if err != nil {
		t.Fatalf("Documents failed: %v", err)
	}
	if len(docs) < 4 {
		t.Fatalf("expected >= 4 seeded documents, got %d", len(docs))
	}

	chapters, err := st.Chapters()
	if err != nil {
		t.Fatalf("Chapters failed: %v", err)
	}
	if len(chapters) != 4 {
		t.Fatalf("expected 4 seeded chapters, got %d", len(chapters))
	}
}

func TestServiceCRUDAndAuditLog(t *testing.T) {
	st := openTestStore(t)

	newSvc := Service{
		Slug:            "biblioteca-ieee",
		Title:           "Biblioteca Digital",
		Summary:         "Acesso a publicações técnicas.",
		Category:        "Documentação",
		Group:           "membros",
		Icon:            "docs",
		State:           "Ativo",
		StateTone:       "active",
		Access:          "Conta do Ramo",
		TargetURL:       "https://ieeexplore.ieee.org",
		ContentMarkdown: "## Guia\n\n<script>alert(1)</script>\n\nTexto seguro.",
		Visible:         true,
	}

	if err := st.CreateService(newSvc, "admin_user"); err != nil {
		t.Fatalf("CreateService failed: %v", err)
	}

	got, html, err := st.ServiceBySlug("biblioteca-ieee", false)
	if err != nil {
		t.Fatalf("ServiceBySlug failed: %v", err)
	}
	if got.Title != "Biblioteca Digital" || got.Hostname != "ieeexplore.ieee.org" {
		t.Errorf("unexpected service: %+v", got)
	}
	if strings.Contains(html, "<script") || !strings.Contains(html, "Texto seguro.") {
		t.Errorf("unexpected sanitized html: %s", html)
	}

	newSvc.Visible = false
	if err := st.UpdateService("biblioteca-ieee", newSvc, "admin_user"); err != nil {
		t.Fatalf("UpdateService failed: %v", err)
	}
	if _, _, err := st.ServiceBySlug("biblioteca-ieee", false); err != ErrNotFound {
		t.Errorf("expected ErrNotFound for hidden service in public read, got %v", err)
	}

	if err := st.DeleteService("biblioteca-ieee", "admin_user"); err != nil {
		t.Fatalf("DeleteService failed: %v", err)
	}

	logs, err := st.ListAuditLogs(10)
	if err != nil {
		t.Fatalf("ListAuditLogs failed: %v", err)
	}
	if len(logs) < 3 {
		t.Errorf("expected >= 3 audit logs, got %d", len(logs))
	}
}

func TestChapterOfficersAtomicUpdateAndSettings(t *testing.T) {
	st := openTestStore(t)

	ch, err := st.ChapterBySlug("cs")
	if err != nil {
		t.Fatalf("ChapterBySlug failed: %v", err)
	}
	ch.Officers = []Officer{
		{Role: "Chair", Name: "Nova Presidência"},
	}
	if err := st.UpdateChapter("cs", ch, "kaynan"); err != nil {
		t.Fatalf("UpdateChapter failed: %v", err)
	}

	updated, err := st.ChapterBySlug("cs")
	if err != nil {
		t.Fatalf("ChapterBySlug after update failed: %v", err)
	}
	if len(updated.Officers) != 1 || updated.Officers[0].Name != "Nova Presidência" {
		t.Errorf("unexpected officers after update: %+v", updated.Officers)
	}

	if err := st.UpdateSettings(Settings{
		SupportEmail: "novo@ieeeiffcampos.com.br",
		AccountURL:   "https://sso.ieeeiffcampos.com.br",
		WebsiteURL:   "https://ieeeiffcampos.com.br",
	}, "kaynan"); err != nil {
		t.Fatalf("UpdateSettings failed: %v", err)
	}

	pub := st.PublicConfig()
	if pub.SupportEmail != "novo@ieeeiffcampos.com.br" || pub.WebsiteURL != "https://ieeeiffcampos.com.br" {
		t.Errorf("unexpected PublicConfig: %+v", pub)
	}
}
