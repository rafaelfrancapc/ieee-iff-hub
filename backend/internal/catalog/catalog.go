package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/ieee-iff-campos/hub/internal/config"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"gopkg.in/yaml.v3"
)

var ErrNotFound = errors.New("item não encontrado no catálogo")

type rawCatalog struct {
	Services  []Service `yaml:"services"`
	Documents []Document `yaml:"documents"`
	Chapters  []Chapter  `yaml:"chapters"`
}

// Service represents an operational service or module in the HUB catalog.
type Service struct {
	Slug           string `yaml:"slug" json:"slug"`
	Title          string `yaml:"title" json:"title"`
	Summary        string `yaml:"summary" json:"summary"`
	Category       string `yaml:"category" json:"category"`
	Group          string `yaml:"group" json:"group"`
	Software       string `yaml:"software" json:"software"`
	Icon           string `yaml:"icon" json:"icon"`
	State          string `yaml:"state" json:"state"`
	StateTone      string `yaml:"stateTone" json:"stateTone"`
	EffectiveState string `yaml:"-" json:"effectiveState"`
	EffectiveTone  string `yaml:"-" json:"effectiveTone"`
	Access         string `yaml:"access" json:"access"`
	Source         string `yaml:"source" json:"source"`
	Content        string `yaml:"content" json:"-"`
	LinkKey        string `yaml:"linkKey" json:"linkKey"`
	ExternalURL    string `yaml:"externalUrl" json:"-"`
	TargetURL      string `yaml:"-" json:"targetUrl"`
	Hostname       string `yaml:"-" json:"hostname"`
	Configured     bool   `yaml:"-" json:"configured"`
}

// Document represents a public guide or reference document.
type Document struct {
	Slug     string `yaml:"slug" json:"slug"`
	Title    string `yaml:"title" json:"title"`
	Summary  string `yaml:"summary" json:"summary"`
	Category string `yaml:"category" json:"category"`
	State    string `yaml:"state" json:"state"`
	Access   string `yaml:"access" json:"access"`
	Source   string `yaml:"source" json:"source"`
	Content  string `yaml:"content" json:"-"`
}

// Officer represents a chapter board member.
type Officer struct {
	Role string `yaml:"role" json:"role"`
	Name string `yaml:"name" json:"name"`
}

// Chapter represents an IEEE Student Branch Chapter.
type Chapter struct {
	Slug     string    `yaml:"slug" json:"slug"`
	Acronym  string    `yaml:"acronym" json:"acronym"`
	Name     string    `yaml:"name" json:"name"`
	State    string    `yaml:"state" json:"state"`
	Logo     string    `yaml:"logo" json:"logo"`
	Officers []Officer `yaml:"officers" json:"officers"`
}

// SearchResult is a unified search hit across services, documents, and chapters.
type SearchResult struct {
	Kind     string `json:"kind"`
	KindLabel string `json:"kindLabel"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	Category string `json:"category"`
	Badge    string `json:"badge"`
	Hostname string `json:"hostname,omitempty"`
	Route    string `json:"route"`
	TargetURL string `json:"targetUrl,omitempty"`
}

// Store holds the immutable loaded catalog, rendered markdown cache, and search helpers.
type Store struct {
	services  []Service
	documents []Document
	chapters  []Chapter
	docHTML   map[string]string
}

// NewStore loads the embedded YAML catalog and pre-renders all embedded markdown guides.
func NewStore(cfg config.Config) (*Store, error) {
	rawBytes, err := embeddedData.ReadFile("data/catalogo.yml")
	if err != nil {
		return nil, fmt.Errorf("falha ao ler catalogo.yml: %w", err)
	}

	var parsed rawCatalog
	if err := yaml.Unmarshal(rawBytes, &parsed); err != nil {
		return nil, fmt.Errorf("falha ao interpretar catalogo.yml: %w", err)
	}

	renderer := newMarkdownRenderer()
	docHTML := make(map[string]string)

	for i := range parsed.Services {
		svc := &parsed.Services[i]
		target := svc.ExternalURL
		if svc.LinkKey != "" {
			target = cfg.ServiceURL(svc.LinkKey)
		}
		svc.TargetURL = target
		svc.Hostname = config.Hostname(target)
		svc.Configured = target != ""
		svc.EffectiveState, svc.EffectiveTone = resolveServiceState(*svc)

		if svc.Content != "" {
			if _, ok := docHTML[svc.Content]; !ok {
				html, err := renderer.renderFile(svc.Content)
				if err != nil {
					return nil, err
				}
				docHTML[svc.Content] = html
			}
		}
	}

	for _, doc := range parsed.Documents {
		if doc.Content != "" {
			if _, ok := docHTML[doc.Content]; !ok {
				html, err := renderer.renderFile(doc.Content)
				if err != nil {
					return nil, err
				}
				docHTML[doc.Content] = html
			}
		}
	}

	return &Store{
		services:  parsed.Services,
		documents: parsed.Documents,
		chapters:  parsed.Chapters,
		docHTML:   docHTML,
	}, nil
}

func resolveServiceState(svc Service) (string, string) {
	if svc.Configured {
		if svc.StateTone == "restricted" {
			return svc.State, "restricted"
		}
		return "Ativo", "active"
	}
	if svc.StateTone == "restricted" {
		return svc.State, "restricted"
	}
	if svc.State != "" {
		return svc.State, "planned"
	}
	return "Em preparação", "planned"
}

// Services returns all services, optionally filtered by query, category, or group.
func (s *Store) Services(query, category, group string) []Service {
	q := normalizeText(query)
	cat := normalizeText(category)
	grp := normalizeText(group)

	out := make([]Service, 0, len(s.services))
	for _, svc := range s.services {
		if cat != "" && normalizeText(svc.Category) != cat {
			continue
		}
		if grp != "" && normalizeText(svc.Group) != grp {
			continue
		}
		if q != "" && !matchesAny(q, svc.Title, svc.Summary, svc.Software, svc.Hostname, svc.Category, svc.Access) {
			continue
		}
		out = append(out, svc)
	}
	return out
}

// ServiceBySlug returns a single service and its rendered HTML guide.
func (s *Store) ServiceBySlug(slug string) (Service, string, error) {
	for _, svc := range s.services {
		if svc.Slug == slug {
			return svc, s.docHTML[svc.Content], nil
		}
	}
	return Service{}, "", ErrNotFound
}

// Documents returns all public documents, optionally filtered by query or category.
func (s *Store) Documents(query, category string) []Document {
	q := normalizeText(query)
	cat := normalizeText(category)

	out := make([]Document, 0, len(s.documents))
	for _, doc := range s.documents {
		if cat != "" && normalizeText(doc.Category) != cat {
			continue
		}
		if q != "" && !matchesAny(q, doc.Title, doc.Summary, doc.Category, doc.Source) {
			continue
		}
		out = append(out, doc)
	}
	return out
}

// DocumentBySlug returns a single document and its rendered HTML content.
func (s *Store) DocumentBySlug(slug string) (Document, string, error) {
	for _, doc := range s.documents {
		if doc.Slug == slug {
			return doc, s.docHTML[doc.Content], nil
		}
	}
	return Document{}, "", ErrNotFound
}

// Chapters returns all Student Branch chapters.
func (s *Store) Chapters() []Chapter {
	return slices.Clone(s.chapters)
}

// ChapterBySlug returns a chapter by its slug.
func (s *Store) ChapterBySlug(slug string) (Chapter, error) {
	for _, ch := range s.chapters {
		if ch.Slug == slug {
			return ch, nil
		}
	}
	return Chapter{}, ErrNotFound
}

// Search performs accent-insensitive search across services, documents, and chapters/officers.
func (s *Store) Search(query, kind string) []SearchResult {
	q := normalizeText(query)
	k := normalizeText(kind)

	results := make([]SearchResult, 0)

	if k == "" || k == "servicos" || k == "servico" {
		for _, svc := range s.services {
			if q == "" || matchesAny(q, svc.Title, svc.Summary, svc.Software, svc.Hostname, svc.Category, svc.Access) {
				results = append(results, SearchResult{
					Kind:      "servico",
					KindLabel: "Serviço",
					Title:     svc.Title,
					Summary:   svc.Summary,
					Category:  svc.Category,
					Badge:     svc.EffectiveState,
					Hostname:  svc.Hostname,
					Route:     "/servicos/" + svc.Slug,
					TargetURL: svc.TargetURL,
				})
			}
		}
	}

	if k == "" || k == "documentos" || k == "documento" {
		for _, doc := range s.documents {
			if q == "" || matchesAny(q, doc.Title, doc.Summary, doc.Category, doc.Source) {
				results = append(results, SearchResult{
					Kind:      "documento",
					KindLabel: "Documento",
					Title:     doc.Title,
					Summary:   doc.Summary,
					Category:  doc.Category,
					Badge:     doc.State,
					Route:     "/documentos/" + doc.Slug,
				})
			}
		}
	}

	if k == "" || k == "capitulos" || k == "capitulo" {
		for _, ch := range s.chapters {
			fields := []string{ch.Acronym, ch.Name, ch.State}
			for _, off := range ch.Officers {
				fields = append(fields, off.Role, off.Name)
			}
			if q == "" || matchesAny(q, fields...) {
				badge := "Diretoria"
				if ch.State != "" {
					badge = ch.State
				}
				results = append(results, SearchResult{
					Kind:      "capitulo",
					KindLabel: "Capítulo",
					Title:     ch.Acronym + " — " + ch.Name,
					Summary:   fmt.Sprintf("%d membros na diretoria atual.", len(ch.Officers)),
					Category:  "Capítulos",
					Badge:     badge,
					Route:     "/capitulos/" + ch.Slug,
				})
			}
		}
	}

	return results
}

func matchesAny(normalizedQuery string, fields ...string) bool {
	for _, f := range fields {
		if strings.Contains(normalizeText(f), normalizedQuery) {
			return true
		}
	}
	return false
}

func normalizeText(input string) string {
	trimmed := strings.TrimSpace(strings.ToLower(input))
	if trimmed == "" {
		return ""
	}
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	res, _, err := transform.String(t, trimmed)
	if err != nil {
		return trimmed
	}
	return res
}
