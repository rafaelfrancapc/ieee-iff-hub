package config

import "testing"

func TestLoadCoreDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error loading defaults: %v", err)
	}

	checks := map[string]string{
		"nextcloud":  "https://nuvem.ieeeiffcampos.com.br",
		"account":    "https://sso.ieeeiffcampos.com.br",
		"mail":       "https://mail.ieeeiffcampos.com.br",
		"admin":      "https://admin.ieeeiffcampos.com.br",
		"monitoring": "https://monitoramento.ieeeiffcampos.com.br",
	}

	for key, want := range checks {
		if got := cfg.ServiceURL(key); got != want {
			t.Errorf("ServiceURL(%q) = %q, want %q", key, got, want)
		}
	}

	if cfg.SupportEmail != "suporte@ieeeiffcampos.com.br" {
		t.Errorf("SupportEmail = %q, want suporte@ieeeiffcampos.com.br", cfg.SupportEmail)
	}
	if cfg.DBPath != "./data/hub.db" {
		t.Errorf("DBPath = %q, want ./data/hub.db", cfg.DBPath)
	}
	if !cfg.CookieSecure {
		t.Errorf("expected CookieSecure=true by default")
	}
	if cfg.LDAPBaseDN != "dc=ieeeiffcampos,dc=com,dc=br" {
		t.Errorf("LDAPBaseDN = %q", cfg.LDAPBaseDN)
	}
	if len(cfg.LDAPAdminGroups) != 2 {
		t.Errorf("LDAPAdminGroups = %v, want 2 defaults", cfg.LDAPAdminGroups)
	}
	if got := Hostname(cfg.NextcloudURL); got != "nuvem.ieeeiffcampos.com.br" {
		t.Errorf("Hostname = %q, want nuvem.ieeeiffcampos.com.br", got)
	}
}

func TestLoadCustomOverridesAndClear(t *testing.T) {
	t.Setenv("HUB_NEXTCLOUD_URL", "https://files.example.org")
	t.Setenv("HUB_REPOSITORIES_URL", "")
	t.Setenv("HUB_SUPPORT_EMAIL", "contato@ieeeiffcampos.com.br")
	t.Setenv("HUB_COOKIE_SECURE", "false")
	t.Setenv("HUB_LDAP_URL", "ldap://10.0.0.10:3890")
	t.Setenv("HUB_LDAP_ADMIN_GROUPS", "diretoria, hub_admins")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.NextcloudURL != "https://files.example.org" {
		t.Errorf("NextcloudURL = %q", cfg.NextcloudURL)
	}
	if cfg.RepositoriesURL != "" {
		t.Errorf("RepositoriesURL = %q, want empty", cfg.RepositoriesURL)
	}
	if cfg.SupportEmail != "contato@ieeeiffcampos.com.br" {
		t.Errorf("SupportEmail = %q", cfg.SupportEmail)
	}
	if cfg.CookieSecure {
		t.Errorf("expected CookieSecure=false")
	}
	if cfg.LDAPURL != "ldap://10.0.0.10:3890" {
		t.Errorf("LDAPURL = %q", cfg.LDAPURL)
	}
	if len(cfg.LDAPAdminGroups) != 2 || cfg.LDAPAdminGroups[0] != "diretoria" || cfg.LDAPAdminGroups[1] != "hub_admins" {
		t.Errorf("LDAPAdminGroups = %v", cfg.LDAPAdminGroups)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		env  string
		val  string
	}{
		{"invalid scheme", "HUB_NEXTCLOUD_URL", "javascript:alert(1)"},
		{"ftp scheme", "HUB_MAIL_URL", "ftp://mail.ieeeiffcampos.com.br"},
		{"missing host", "HUB_ACCOUNT_URL", "https:///login"},
		{"embedded userinfo", "HUB_ADMIN_URL", "https://admin:secret@admin.ieeeiffcampos.com.br"},
		{"invalid email", "HUB_SUPPORT_EMAIL", "not-an-email"},
		{"invalid ldap scheme", "HUB_LDAP_URL", "http://10.0.0.10:3890"},
		{"missing ldap host", "HUB_LDAP_URL", "ldap:///dc=example"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.env, tc.val)
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s=%q, got nil", tc.env, tc.val)
			}
		})
	}
}
