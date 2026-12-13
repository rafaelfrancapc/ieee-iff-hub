package auth

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/store"
)

func TestSessionCreateValidateDelete(t *testing.T) {
	cfg, _ := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "auth.db")
	st, err := store.Open(cfg)
	if err != nil {
		t.Fatalf("store.Open failed: %v", err)
	}
	defer func() { _ = st.Close() }()

	mgr := NewSessionManager(st.DB())
	token, csrf, err := mgr.Create("kaynan", "Kaynan Leal")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if token == "" || csrf == "" || token == csrf {
		t.Fatalf("invalid tokens generated")
	}

	sess, ok := mgr.Validate(token)
	if !ok {
		t.Fatalf("expected valid session")
	}
	if sess.Username != "kaynan" || sess.DisplayName != "Kaynan Leal" || sess.CSRFToken != csrf {
		t.Errorf("unexpected session fields: %+v", sess)
	}

	if err := mgr.Delete(token); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, ok := mgr.Validate(token); ok {
		t.Errorf("expected session to be invalid after Delete")
	}
}

func TestHasAllowedGroup(t *testing.T) {
	groups := []string{
		"cn=members,ou=groups,dc=ieeeiffcampos,dc=com,dc=br",
		"cn=hub_admins,ou=groups,dc=ieeeiffcampos,dc=com,dc=br",
	}
	if !hasAllowedGroup(groups, []string{"lldap_admin", "HUB_ADMINS"}) {
		t.Errorf("expected case-insensitive CN match for hub_admins")
	}
	if hasAllowedGroup(groups, []string{"lldap_admin"}) {
		t.Errorf("did not expect match for lldap_admin")
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(3, time.Minute)
	ip := "127.0.0.1"
	for i := 0; i < 3; i++ {
		if !rl.Allow(ip) {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if rl.Allow(ip) {
		t.Fatalf("4th attempt should be blocked")
	}
	if !rl.Allow("10.0.0.2") {
		t.Fatalf("different IP should be allowed")
	}
}
