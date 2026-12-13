package config

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

var emailPattern = regexp.MustCompile(`^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$`)

// Config holds runtime configuration for the HUB server, external services, SQLite, and LLDAP auth.
type Config struct {
	Port                   string
	StaticDir              string
	DBPath                 string
	CookieSecure           bool
	NextcloudURL           string
	AccountURL             string
	MailURL                string
	AdminURL               string
	MonitoringURL          string
	RepositoriesURL        string
	InventoryURL           string
	InternalDocsURL        string
	WebsiteURL             string
	SupportEmail           string
	LDAPURL                string
	LDAPBaseDN             string
	LDAPBindDN             string
	LDAPBindPassword       string
	LDAPAdminGroups        []string
	LDAPInsecureSkipVerify bool
}

// Load reads environment variables, applies defaults, and validates URLs, email, and LDAP settings.
func Load() (Config, error) {
	cfg := Config{
		Port:                   envOrDefault("PORT", "8080"),
		StaticDir:              envOrDefault("STATIC_DIR", "./static"),
		DBPath:                 envOrDefault("HUB_DB_PATH", "./data/hub.db"),
		CookieSecure:           envBool("HUB_COOKIE_SECURE", true),
		NextcloudURL:           envOrDefault("HUB_NEXTCLOUD_URL", "https://nuvem.ieeeiffcampos.com.br"),
		AccountURL:             envOrDefault("HUB_ACCOUNT_URL", "https://sso.ieeeiffcampos.com.br"),
		MailURL:                envOrDefault("HUB_MAIL_URL", "https://mail.ieeeiffcampos.com.br"),
		AdminURL:               envOrDefault("HUB_ADMIN_URL", "https://admin.ieeeiffcampos.com.br"),
		MonitoringURL:          envOrDefault("HUB_MONITORING_URL", "https://monitoramento.ieeeiffcampos.com.br"),
		RepositoriesURL:        strings.TrimSpace(os.Getenv("HUB_REPOSITORIES_URL")),
		InventoryURL:           strings.TrimSpace(os.Getenv("HUB_INVENTORY_URL")),
		InternalDocsURL:        strings.TrimSpace(os.Getenv("HUB_INTERNAL_DOCS_URL")),
		WebsiteURL:             strings.TrimSpace(os.Getenv("HUB_WEBSITE_URL")),
		SupportEmail:           envOrDefault("HUB_SUPPORT_EMAIL", "suporte@ieeeiffcampos.com.br"),
		LDAPURL:                strings.TrimSpace(os.Getenv("HUB_LDAP_URL")),
		LDAPBaseDN:             envOrDefault("HUB_LDAP_BASE_DN", "dc=ieeeiffcampos,dc=com,dc=br"),
		LDAPBindDN:             strings.TrimSpace(os.Getenv("HUB_LDAP_BIND_DN")),
		LDAPBindPassword:       os.Getenv("HUB_LDAP_BIND_PASSWORD"),
		LDAPAdminGroups:        parseCSV(envOrDefault("HUB_LDAP_ADMIN_GROUPS", "hub_admins,lldap_admin")),
		LDAPInsecureSkipVerify: envBool("HUB_LDAP_INSECURE_SKIP_VERIFY", false),
	}

	var err error
	if cfg.NextcloudURL, err = ValidateURL("HUB_NEXTCLOUD_URL", cfg.NextcloudURL); err != nil {
		return Config{}, err
	}
	if cfg.AccountURL, err = ValidateURL("HUB_ACCOUNT_URL", cfg.AccountURL); err != nil {
		return Config{}, err
	}
	if cfg.MailURL, err = ValidateURL("HUB_MAIL_URL", cfg.MailURL); err != nil {
		return Config{}, err
	}
	if cfg.AdminURL, err = ValidateURL("HUB_ADMIN_URL", cfg.AdminURL); err != nil {
		return Config{}, err
	}
	if cfg.MonitoringURL, err = ValidateURL("HUB_MONITORING_URL", cfg.MonitoringURL); err != nil {
		return Config{}, err
	}
	if cfg.RepositoriesURL, err = ValidateURL("HUB_REPOSITORIES_URL", cfg.RepositoriesURL); err != nil {
		return Config{}, err
	}
	if cfg.InventoryURL, err = ValidateURL("HUB_INVENTORY_URL", cfg.InventoryURL); err != nil {
		return Config{}, err
	}
	if cfg.InternalDocsURL, err = ValidateURL("HUB_INTERNAL_DOCS_URL", cfg.InternalDocsURL); err != nil {
		return Config{}, err
	}
	if cfg.WebsiteURL, err = ValidateURL("HUB_WEBSITE_URL", cfg.WebsiteURL); err != nil {
		return Config{}, err
	}
	if cfg.LDAPURL, err = validateLDAPURL("HUB_LDAP_URL", cfg.LDAPURL); err != nil {
		return Config{}, err
	}
	if err := ValidateEmail(cfg.SupportEmail); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// ServiceURL returns the configured external URL for a given catalog linkKey.
func (c Config) ServiceURL(key string) string {
	switch key {
	case "nextcloud":
		return c.NextcloudURL
	case "account":
		return c.AccountURL
	case "mail":
		return c.MailURL
	case "admin":
		return c.AdminURL
	case "monitoring":
		return c.MonitoringURL
	case "repositories":
		return c.RepositoriesURL
	case "inventory":
		return c.InventoryURL
	case "internal-docs":
		return c.InternalDocsURL
	default:
		return ""
	}
}

// Hostname extracts the host (without scheme or path) from an HTTP(S) URL.
func Hostname(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Host
}

// ValidateURL ensures a URL is either empty or an HTTP(S) URL with a host and no embedded credentials.
func ValidateURL(name, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("%s inválida: %w", name, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%s deve usar esquema http ou https", name)
	}
	if u.Host == "" {
		return "", fmt.Errorf("%s deve informar um host válido", name)
	}
	if u.User != nil {
		return "", fmt.Errorf("%s não pode conter credenciais na URL", name)
	}
	return u.String(), nil
}

// ValidateEmail ensures an email address is either empty or syntactically valid.
func ValidateEmail(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" && !emailPattern.MatchString(trimmed) {
		return fmt.Errorf("e-mail de suporte inválido: %q", trimmed)
	}
	return nil
}

func validateLDAPURL(name, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("%s inválida: %w", name, err)
	}
	if u.Scheme != "ldap" && u.Scheme != "ldaps" {
		return "", fmt.Errorf("%s deve usar esquema ldap ou ldaps", name)
	}
	if u.Host == "" {
		return "", fmt.Errorf("%s deve informar um host válido", name)
	}
	return u.String(), nil
}

func envOrDefault(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(val)
}

func envBool(key string, fallback bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "false", "0", "no", "off":
		return false
	case "true", "1", "yes", "on":
		return true
	default:
		return fallback
	}
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
