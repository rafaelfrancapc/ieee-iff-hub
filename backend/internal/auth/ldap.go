package auth

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
	"github.com/ieee-iff-campos/hub/internal/config"
)

var (
	ErrNotConfigured      = errors.New("autenticação LLDAP não configurada")
	ErrInvalidCredentials = errors.New("usuário ou senha inválidos")
	ErrNotAuthorized      = errors.New("usuário autenticado, mas sem permissão administrativa")
	ErrLDAPUnavailable    = errors.New("servidor de autenticação indisponível")
)

// Identity represents an authenticated administrator from LLDAP.
type Identity struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

// Authenticator verifies user credentials and admin group membership.
type Authenticator interface {
	Authenticate(ctx context.Context, username, password string) (Identity, error)
}

// LDAPAuthenticator authenticates users against an LLDAP / LDAPv3 server.
type LDAPAuthenticator struct {
	url                string
	baseDN             string
	bindDN             string
	bindPassword       string
	adminGroups        []string
	insecureSkipVerify bool
}

// NewLDAPAuthenticator constructs an LDAPAuthenticator from runtime config.
func NewLDAPAuthenticator(cfg config.Config) *LDAPAuthenticator {
	return &LDAPAuthenticator{
		url:                cfg.LDAPURL,
		baseDN:             cfg.LDAPBaseDN,
		bindDN:             cfg.LDAPBindDN,
		bindPassword:       cfg.LDAPBindPassword,
		adminGroups:        cfg.LDAPAdminGroups,
		insecureSkipVerify: cfg.LDAPInsecureSkipVerify,
	}
}

// Authenticate verifies username/password against LLDAP and checks admin group membership.
func (a *LDAPAuthenticator) Authenticate(ctx context.Context, username, password string) (Identity, error) {
	if a.url == "" {
		return Identity{}, ErrNotConfigured
	}
	user := strings.TrimSpace(username)
	if user == "" || password == "" {
		return Identity{}, ErrInvalidCredentials
	}

	dialer := &net.Dialer{Timeout: 8 * time.Second}
	if deadline, ok := ctx.Deadline(); ok {
		dialer.Deadline = deadline
	}

	dialOpts := []ldap.DialOpt{ldap.DialWithDialer(dialer)}
	if strings.HasPrefix(strings.ToLower(a.url), "ldaps://") {
		dialOpts = append(dialOpts, ldap.DialWithTLSConfig(&tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: a.insecureSkipVerify, //nolint:gosec // configurable for self-signed internal LLDAP certs
		}))
	}

	conn, err := ldap.DialURL(a.url, dialOpts...)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %v", ErrLDAPUnavailable, err)
	}
	defer conn.Close()
	conn.SetTimeout(8 * time.Second)

	var userDN string
	var entry *ldap.Entry

	if a.bindDN != "" {
		// Mode A: Service bind to look up user by uid or mail, then bind as user
		if err := conn.Bind(a.bindDN, a.bindPassword); err != nil {
			return Identity{}, fmt.Errorf("%w: falha no bind de serviço: %v", ErrLDAPUnavailable, err)
		}
		peopleBase := "ou=people," + a.baseDN
		escaped := ldap.EscapeFilter(user)
		sr, err := conn.Search(ldap.NewSearchRequest(
			peopleBase,
			ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, 8, false,
			fmt.Sprintf("(|(uid=%s)(mail=%s))", escaped, escaped),
			[]string{"uid", "cn", "displayName", "mail", "memberOf"},
			nil,
		))
		if err != nil || len(sr.Entries) == 0 {
			return Identity{}, ErrInvalidCredentials
		}
		entry = sr.Entries[0]
		userDN = entry.DN

		if err := conn.Bind(userDN, password); err != nil {
			return Identity{}, ErrInvalidCredentials
		}
	} else {
		// Mode B: Direct user bind (LLDAP default DN pattern: uid=<user>,ou=people,<baseDN>)
		userDN = fmt.Sprintf("uid=%s,ou=people,%s", ldap.EscapeDN(user), a.baseDN)
		if err := conn.Bind(userDN, password); err != nil {
			return Identity{}, ErrInvalidCredentials
		}

		sr, err := conn.Search(ldap.NewSearchRequest(
			userDN,
			ldap.ScopeBaseObject, ldap.NeverDerefAliases, 1, 8, false,
			"(objectClass=*)",
			[]string{"uid", "cn", "displayName", "mail", "memberOf"},
			nil,
		))
		if err != nil || len(sr.Entries) == 0 {
			return Identity{}, ErrInvalidCredentials
		}
		entry = sr.Entries[0]
	}

	groups := entry.GetAttributeValues("memberOf")
	if len(groups) == 0 {
		// Fallback: query ou=groups,<baseDN> for membership
		groupsBase := "ou=groups," + a.baseDN
		escapedDN := ldap.EscapeFilter(userDN)
		gsr, err := conn.Search(ldap.NewSearchRequest(
			groupsBase,
			ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 50, 8, false,
			fmt.Sprintf("(|(member=%s)(uniqueMember=%s))", escapedDN, escapedDN),
			[]string{"cn"},
			nil,
		))
		if err == nil {
			for _, g := range gsr.Entries {
				if cn := g.GetAttributeValue("cn"); cn != "" {
					groups = append(groups, cn)
				}
			}
		}
	}

	if !hasAllowedGroup(groups, a.adminGroups) {
		return Identity{}, ErrNotAuthorized
	}

	uid := entry.GetAttributeValue("uid")
	if uid == "" {
		uid = user
	}
	displayName := entry.GetAttributeValue("displayName")
	if displayName == "" {
		displayName = entry.GetAttributeValue("cn")
	}
	if displayName == "" {
		displayName = uid
	}

	return Identity{
		Username:    uid,
		DisplayName: displayName,
		Email:       entry.GetAttributeValue("mail"),
	}, nil
}

func hasAllowedGroup(userGroups, allowed []string) bool {
	if len(allowed) == 0 {
		return false
	}
	for _, g := range userGroups {
		cn := extractCN(g)
		for _, want := range allowed {
			if strings.EqualFold(cn, want) || strings.EqualFold(strings.TrimSpace(g), want) {
				return true
			}
		}
	}
	return false
}

func extractCN(dnOrName string) string {
	trimmed := strings.TrimSpace(dnOrName)
	parsed, err := ldap.ParseDN(trimmed)
	if err == nil && len(parsed.RDNs) > 0 {
		for _, attr := range parsed.RDNs[0].Attributes {
			if strings.EqualFold(attr.Type, "cn") {
				return attr.Value
			}
		}
	}
	return trimmed
}
