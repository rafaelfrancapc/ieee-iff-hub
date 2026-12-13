package store

import "time"

// Service represents a redirection card / service entry stored in SQLite.
type Service struct {
	Slug            string `json:"slug"`
	Title           string `json:"title"`
	Summary         string `json:"summary"`
	Category        string `json:"category"`
	Group           string `json:"group"`
	Software        string `json:"software"`
	Icon            string `json:"icon"`
	State           string `json:"state"`
	StateTone       string `json:"stateTone"`
	EffectiveState  string `json:"effectiveState"`
	EffectiveTone   string `json:"effectiveTone"`
	Access          string `json:"access"`
	Source          string `json:"source"`
	LinkKey         string `json:"linkKey"`
	TargetURL       string `json:"targetUrl"`
	Hostname        string `json:"hostname"`
	Configured      bool   `json:"configured"`
	ContentMarkdown string `json:"contentMarkdown,omitempty"`
	SortOrder       int    `json:"sortOrder"`
	Visible         bool   `json:"visible"`
}

// Document represents a public guide or reference document stored in SQLite.
type Document struct {
	Slug            string `json:"slug"`
	Title           string `json:"title"`
	Summary         string `json:"summary"`
	Category        string `json:"category"`
	State           string `json:"state"`
	Access          string `json:"access"`
	Source          string `json:"source"`
	ContentMarkdown string `json:"contentMarkdown,omitempty"`
	SortOrder       int    `json:"sortOrder"`
}

// Officer represents a chapter board member.
type Officer struct {
	Role string `json:"role"`
	Name string `json:"name"`
}

// Chapter represents an IEEE Student Branch Chapter.
type Chapter struct {
	Slug      string    `json:"slug"`
	Acronym   string    `json:"acronym"`
	Name      string    `json:"name"`
	State     string    `json:"state"`
	Logo      string    `json:"logo"`
	SortOrder int       `json:"sortOrder"`
	Officers  []Officer `json:"officers"`
}

// Settings holds editable portal-wide configuration stored in SQLite.
type Settings struct {
	SupportEmail string `json:"supportEmail"`
	AccountURL   string `json:"accountUrl"`
	WebsiteURL   string `json:"websiteUrl"`
}

// PublicConfig represents safe configuration exposed to the public SPA.
type PublicConfig struct {
	AccountURL      string `json:"accountUrl"`
	AccountHost     string `json:"accountHost"`
	NextcloudURL    string `json:"nextcloudUrl"`
	MailURL         string `json:"mailUrl"`
	AdminURL        string `json:"adminUrl"`
	MonitoringURL   string `json:"monitoringUrl"`
	RepositoriesURL string `json:"repositoriesUrl,omitempty"`
	InventoryURL    string `json:"inventoryUrl,omitempty"`
	InternalDocsURL string `json:"internalDocsUrl,omitempty"`
	WebsiteURL      string `json:"websiteUrl,omitempty"`
	SupportEmail    string `json:"supportEmail,omitempty"`
}

// SearchResult is a unified search hit across services, documents, and chapters.
type SearchResult struct {
	Kind      string `json:"kind"`
	KindLabel string `json:"kindLabel"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Category  string `json:"category"`
	Badge     string `json:"badge"`
	Hostname  string `json:"hostname,omitempty"`
	Route     string `json:"route"`
	TargetURL string `json:"targetUrl,omitempty"`
}

// AuditLog records an administrative change in SQLite.
type AuditLog struct {
	ID         int64     `json:"id"`
	Username   string    `json:"username"`
	Action     string    `json:"action"`
	EntityType string    `json:"entityType"`
	EntitySlug string    `json:"entitySlug"`
	Summary    string    `json:"summary"`
	CreatedAt  time.Time `json:"createdAt"`
}
