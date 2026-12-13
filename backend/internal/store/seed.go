package store

import (
	"fmt"
	"time"

	"github.com/ieee-iff-campos/hub/internal/catalog"
	"github.com/ieee-iff-campos/hub/internal/config"
	"gopkg.in/yaml.v3"
)

type rawCatalog struct {
	Services  []catalog.Service  `yaml:"services"`
	Documents []catalog.Document `yaml:"documents"`
	Chapters  []catalog.Chapter  `yaml:"chapters"`
}

func (s *Store) seedIfEmpty() error {
	var svcCount, docCount, chCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM services`).Scan(&svcCount); err != nil {
		return err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM documents`).Scan(&docCount); err != nil {
		return err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM chapters`).Scan(&chCount); err != nil {
		return err
	}

	if svcCount > 0 || docCount > 0 || chCount > 0 {
		return s.seedDefaultSettings()
	}

	rawBytes, err := catalog.ReadEmbeddedCatalogBytes()
	if err != nil {
		return fmt.Errorf("falha ao ler catalogo.yml embutido: %w", err)
	}
	var parsed rawCatalog
	if err := yaml.Unmarshal(rawBytes, &parsed); err != nil {
		return fmt.Errorf("falha ao interpretar catalogo.yml: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)

	for idx, svc := range parsed.Services {
		target := svc.ExternalURL
		if svc.LinkKey != "" {
			target = s.cfg.ServiceURL(svc.LinkKey)
		}
		md, err := catalog.ReadEmbeddedMarkdown(svc.Content)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO services (slug, title, summary, category, grp, software, icon, state, state_tone, access, source, link_key, target_url, content_md, sort_order, visible, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)`,
			svc.Slug, svc.Title, svc.Summary, svc.Category, svc.Group, svc.Software,
			svc.Icon, svc.State, svc.StateTone, svc.Access, svc.Source, svc.LinkKey,
			target, md, idx+1, now,
		); err != nil {
			return err
		}
	}

	for idx, doc := range parsed.Documents {
		md, err := catalog.ReadEmbeddedMarkdown(doc.Content)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO documents (slug, title, summary, category, state, access, source, content_md, sort_order, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			doc.Slug, doc.Title, doc.Summary, doc.Category, doc.State, doc.Access, doc.Source, md, idx+1, now,
		); err != nil {
			return err
		}
	}

	for idx, ch := range parsed.Chapters {
		if _, err := tx.Exec(
			`INSERT INTO chapters (slug, acronym, name, state, logo, sort_order, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			ch.Slug, ch.Acronym, ch.Name, ch.State, ch.Logo, idx+1, now,
		); err != nil {
			return err
		}
		for oIdx, off := range ch.Officers {
			if _, err := tx.Exec(
				`INSERT INTO chapter_officers (chapter_slug, role, name, sort_order) VALUES (?, ?, ?, ?)`,
				ch.Slug, off.Role, off.Name, oIdx+1,
			); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return s.seedDefaultSettings()
}

func (s *Store) seedDefaultSettings() error {
	defaults := map[string]string{
		"support_email": s.cfg.SupportEmail,
		"website_url":   s.cfg.WebsiteURL,
		"account_url":   s.cfg.AccountURL,
	}
	for k, v := range defaults {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)`,
			k, v,
		); err != nil {
			return err
		}
	}
	return nil
}

func resolveServiceComputed(svc *Service) {
	svc.Hostname = config.Hostname(svc.TargetURL)
	svc.Configured = svc.TargetURL != ""
	if svc.Configured {
		if svc.StateTone == "restricted" {
			svc.EffectiveState = svc.State
			svc.EffectiveTone = "restricted"
			return
		}
		svc.EffectiveState = "Ativo"
		svc.EffectiveTone = "active"
		return
	}
	if svc.StateTone == "restricted" {
		svc.EffectiveState = svc.State
		svc.EffectiveTone = "restricted"
		return
	}
	if svc.State != "" {
		svc.EffectiveState = svc.State
	} else {
		svc.EffectiveState = "Em breve"
	}
	svc.EffectiveTone = "planned"
}
