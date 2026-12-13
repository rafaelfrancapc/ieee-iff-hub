package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/ieee-iff-campos/hub/internal/catalog"
	"github.com/ieee-iff-campos/hub/internal/config"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"
)

var (
	ErrNotFound = errors.New("item não encontrado")
	ErrConflict = errors.New("identificador (slug) já existente")
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS services (
	slug        TEXT PRIMARY KEY,
	title       TEXT NOT NULL,
	summary     TEXT NOT NULL,
	category    TEXT NOT NULL,
	grp         TEXT NOT NULL,
	software    TEXT NOT NULL DEFAULT '',
	icon        TEXT NOT NULL DEFAULT 'docs',
	state       TEXT NOT NULL DEFAULT '',
	state_tone  TEXT NOT NULL DEFAULT 'active',
	access      TEXT NOT NULL DEFAULT 'Conta do Ramo',
	source      TEXT NOT NULL DEFAULT '',
	link_key    TEXT NOT NULL DEFAULT '',
	target_url  TEXT NOT NULL DEFAULT '',
	content_md  TEXT NOT NULL DEFAULT '',
	sort_order  INTEGER NOT NULL DEFAULT 0,
	visible     INTEGER NOT NULL DEFAULT 1,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS documents (
	slug        TEXT PRIMARY KEY,
	title       TEXT NOT NULL,
	summary     TEXT NOT NULL,
	category    TEXT NOT NULL,
	state       TEXT NOT NULL DEFAULT 'Guia de acesso',
	access      TEXT NOT NULL DEFAULT 'Público',
	source      TEXT NOT NULL DEFAULT '',
	content_md  TEXT NOT NULL DEFAULT '',
	sort_order  INTEGER NOT NULL DEFAULT 0,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS chapters (
	slug        TEXT PRIMARY KEY,
	acronym     TEXT NOT NULL,
	name        TEXT NOT NULL,
	state       TEXT NOT NULL DEFAULT '',
	logo        TEXT NOT NULL,
	sort_order  INTEGER NOT NULL DEFAULT 0,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS chapter_officers (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	chapter_slug TEXT NOT NULL REFERENCES chapters(slug) ON DELETE CASCADE,
	role         TEXT NOT NULL,
	name         TEXT NOT NULL,
	sort_order   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS admin_sessions (
	token_hash   TEXT PRIMARY KEY,
	username     TEXT NOT NULL,
	display_name TEXT NOT NULL,
	csrf_token   TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	expires_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_logs (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	username    TEXT NOT NULL,
	action      TEXT NOT NULL,
	entity_type TEXT NOT NULL,
	entity_slug TEXT NOT NULL,
	summary     TEXT NOT NULL,
	created_at  TEXT NOT NULL
);
`

// Store manages SQLite persistence for services, documents, chapters, settings, sessions, and audit logs.
type Store struct {
	db  *sql.DB
	cfg config.Config
}

// Open initializes the SQLite database, applies pragmas and schema, and seeds initial data if empty.
func Open(cfg config.Config) (*Store, error) {
	dbPath := cfg.DBPath
	if dbPath == "" {
		dbPath = "./data/hub.db"
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		dir := filepath.Dir(dbPath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, fmt.Errorf("não foi possível criar diretório do banco %q: %w", dir, err)
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir SQLite: %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		`PRAGMA journal_mode=WAL;`,
		`PRAGMA foreign_keys=ON;`,
		`PRAGMA busy_timeout=5000;`,
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("erro ao aplicar pragma %q: %w", p, err)
		}
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("erro ao criar schema SQLite: %w", err)
	}

	s := &Store{db: db, cfg: cfg}
	if err := s.seedIfEmpty(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("erro ao popular dados iniciais: %w", err)
	}
	return s, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// DB exposes the underlying *sql.DB for session management.
func (s *Store) DB() *sql.DB {
	return s.db
}

// PublicConfig returns public configuration merged with editable settings stored in SQLite.
func (s *Store) PublicConfig() PublicConfig {
	st, err := s.GetSettings()
	if err != nil {
		st = Settings{
			SupportEmail: s.cfg.SupportEmail,
			AccountURL:   s.cfg.AccountURL,
			WebsiteURL:   s.cfg.WebsiteURL,
		}
	}
	accountURL := st.AccountURL
	if accountURL == "" {
		accountURL = s.cfg.AccountURL
	}
	return PublicConfig{
		AccountURL:      accountURL,
		AccountHost:     config.Hostname(accountURL),
		NextcloudURL:    s.cfg.NextcloudURL,
		MailURL:         s.cfg.MailURL,
		AdminURL:        s.cfg.AdminURL,
		MonitoringURL:   s.cfg.MonitoringURL,
		RepositoriesURL: s.cfg.RepositoriesURL,
		InventoryURL:    s.cfg.InventoryURL,
		InternalDocsURL: s.cfg.InternalDocsURL,
		WebsiteURL:      st.WebsiteURL,
		SupportEmail:    st.SupportEmail,
	}
}

// Services returns services filtered by query, category, group, and visibility.
func (s *Store) Services(query, category, group string, includeHidden bool) ([]Service, error) {
	rows, err := s.db.Query(
		`SELECT slug, title, summary, category, grp, software, icon, state, state_tone, access, source, link_key, target_url, content_md, sort_order, visible
		 FROM services
		 ORDER BY sort_order ASC, title ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	q := normalizeText(query)
	cat := normalizeText(category)
	grp := normalizeText(group)

	out := make([]Service, 0)
	for rows.Next() {
		var svc Service
		var vis int
		if err := rows.Scan(
			&svc.Slug, &svc.Title, &svc.Summary, &svc.Category, &svc.Group,
			&svc.Software, &svc.Icon, &svc.State, &svc.StateTone, &svc.Access,
			&svc.Source, &svc.LinkKey, &svc.TargetURL, &svc.ContentMarkdown,
			&svc.SortOrder, &vis,
		); err != nil {
			return nil, err
		}
		svc.Visible = vis == 1
		if !includeHidden && !svc.Visible {
			continue
		}
		resolveServiceComputed(&svc)
		if !includeHidden {
			// Do not expose raw markdown in public list responses
			svc.ContentMarkdown = ""
		}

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
	return out, rows.Err()
}

// ServiceBySlug returns a service and its sanitized HTML guide.
func (s *Store) ServiceBySlug(slug string, includeHidden bool) (Service, string, error) {
	var svc Service
	var vis int
	err := s.db.QueryRow(
		`SELECT slug, title, summary, category, grp, software, icon, state, state_tone, access, source, link_key, target_url, content_md, sort_order, visible
		 FROM services WHERE slug = ?`,
		slug,
	).Scan(
		&svc.Slug, &svc.Title, &svc.Summary, &svc.Category, &svc.Group,
		&svc.Software, &svc.Icon, &svc.State, &svc.StateTone, &svc.Access,
		&svc.Source, &svc.LinkKey, &svc.TargetURL, &svc.ContentMarkdown,
		&svc.SortOrder, &vis,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Service{}, "", ErrNotFound
	}
	if err != nil {
		return Service{}, "", err
	}
	svc.Visible = vis == 1
	if !includeHidden && !svc.Visible {
		return Service{}, "", ErrNotFound
	}
	resolveServiceComputed(&svc)
	html, err := catalog.RenderMarkdown(svc.ContentMarkdown)
	if err != nil {
		return Service{}, "", err
	}
	if !includeHidden {
		svc.ContentMarkdown = ""
	}
	return svc, html, nil
}

// CreateService inserts a new service and logs an audit entry.
func (s *Store) CreateService(svc Service, actor string) error {
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM services WHERE slug = ?`, svc.Slug).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return ErrConflict
	}

	if svc.SortOrder == 0 {
		var maxOrder sql.NullInt64
		_ = s.db.QueryRow(`SELECT MAX(sort_order) FROM services`).Scan(&maxOrder)
		svc.SortOrder = int(maxOrder.Int64) + 1
	}

	now := time.Now().UTC().Format(time.RFC3339)
	vis := 0
	if svc.Visible {
		vis = 1
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`INSERT INTO services (slug, title, summary, category, grp, software, icon, state, state_tone, access, source, link_key, target_url, content_md, sort_order, visible, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		svc.Slug, svc.Title, svc.Summary, svc.Category, svc.Group, svc.Software,
		svc.Icon, svc.State, svc.StateTone, svc.Access, svc.Source, svc.LinkKey,
		svc.TargetURL, svc.ContentMarkdown, svc.SortOrder, vis, now,
	); err != nil {
		return err
	}

	if err := insertAuditTx(tx, actor, "create", "service", svc.Slug, "Criou o serviço "+svc.Title); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateService updates an existing service and logs an audit entry.
func (s *Store) UpdateService(slug string, svc Service, actor string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	vis := 0
	if svc.Visible {
		vis = 1
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE services
		 SET title = ?, summary = ?, category = ?, grp = ?, software = ?, icon = ?,
		     state = ?, state_tone = ?, access = ?, source = ?, link_key = ?,
		     target_url = ?, content_md = ?, sort_order = ?, visible = ?, updated_at = ?
		 WHERE slug = ?`,
		svc.Title, svc.Summary, svc.Category, svc.Group, svc.Software, svc.Icon,
		svc.State, svc.StateTone, svc.Access, svc.Source, svc.LinkKey,
		svc.TargetURL, svc.ContentMarkdown, svc.SortOrder, vis, now, slug,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}

	if err := insertAuditTx(tx, actor, "update", "service", slug, "Atualizou o serviço "+svc.Title); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteService removes a service by slug and logs an audit entry.
func (s *Store) DeleteService(slug, actor string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`DELETE FROM services WHERE slug = ?`, slug)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}

	if err := insertAuditTx(tx, actor, "delete", "service", slug, "Removeu o serviço "+slug); err != nil {
		return err
	}
	return tx.Commit()
}

// ReorderServices updates sort_order for services based on the ordered slice of slugs.
func (s *Store) ReorderServices(slugs []string, actor string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for idx, slug := range slugs {
		if _, err := tx.Exec(`UPDATE services SET sort_order = ? WHERE slug = ?`, idx+1, slug); err != nil {
			return err
		}
	}
	if err := insertAuditTx(tx, actor, "reorder", "service", "all", "Reordenou os cartões de serviço"); err != nil {
		return err
	}
	return tx.Commit()
}

// Documents returns public documents filtered by query and category.
func (s *Store) Documents(query, category string, includeMarkdown bool) ([]Document, error) {
	rows, err := s.db.Query(
		`SELECT slug, title, summary, category, state, access, source, content_md, sort_order
		 FROM documents
		 ORDER BY sort_order ASC, title ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	q := normalizeText(query)
	cat := normalizeText(category)

	out := make([]Document, 0)
	for rows.Next() {
		var doc Document
		if err := rows.Scan(
			&doc.Slug, &doc.Title, &doc.Summary, &doc.Category,
			&doc.State, &doc.Access, &doc.Source, &doc.ContentMarkdown, &doc.SortOrder,
		); err != nil {
			return nil, err
		}
		if !includeMarkdown {
			doc.ContentMarkdown = ""
		}
		if cat != "" && normalizeText(doc.Category) != cat {
			continue
		}
		if q != "" && !matchesAny(q, doc.Title, doc.Summary, doc.Category, doc.Source) {
			continue
		}
		out = append(out, doc)
	}
	return out, rows.Err()
}

// DocumentBySlug returns a document and its sanitized HTML content.
func (s *Store) DocumentBySlug(slug string, includeMarkdown bool) (Document, string, error) {
	var doc Document
	err := s.db.QueryRow(
		`SELECT slug, title, summary, category, state, access, source, content_md, sort_order
		 FROM documents WHERE slug = ?`,
		slug,
	).Scan(
		&doc.Slug, &doc.Title, &doc.Summary, &doc.Category,
		&doc.State, &doc.Access, &doc.Source, &doc.ContentMarkdown, &doc.SortOrder,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, "", ErrNotFound
	}
	if err != nil {
		return Document{}, "", err
	}
	html, err := catalog.RenderMarkdown(doc.ContentMarkdown)
	if err != nil {
		return Document{}, "", err
	}
	if !includeMarkdown {
		doc.ContentMarkdown = ""
	}
	return doc, html, nil
}

// CreateDocument inserts a new document and logs an audit entry.
func (s *Store) CreateDocument(doc Document, actor string) error {
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM documents WHERE slug = ?`, doc.Slug).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return ErrConflict
	}

	if doc.SortOrder == 0 {
		var maxOrder sql.NullInt64
		_ = s.db.QueryRow(`SELECT MAX(sort_order) FROM documents`).Scan(&maxOrder)
		doc.SortOrder = int(maxOrder.Int64) + 1
	}

	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`INSERT INTO documents (slug, title, summary, category, state, access, source, content_md, sort_order, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.Slug, doc.Title, doc.Summary, doc.Category, doc.State, doc.Access,
		doc.Source, doc.ContentMarkdown, doc.SortOrder, now,
	); err != nil {
		return err
	}
	if err := insertAuditTx(tx, actor, "create", "document", doc.Slug, "Criou o documento "+doc.Title); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateDocument updates an existing document and logs an audit entry.
func (s *Store) UpdateDocument(slug string, doc Document, actor string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE documents
		 SET title = ?, summary = ?, category = ?, state = ?, access = ?, source = ?, content_md = ?, sort_order = ?, updated_at = ?
		 WHERE slug = ?`,
		doc.Title, doc.Summary, doc.Category, doc.State, doc.Access,
		doc.Source, doc.ContentMarkdown, doc.SortOrder, now, slug,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	if err := insertAuditTx(tx, actor, "update", "document", slug, "Atualizou o documento "+doc.Title); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteDocument removes a document by slug and logs an audit entry.
func (s *Store) DeleteDocument(slug, actor string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`DELETE FROM documents WHERE slug = ?`, slug)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	if err := insertAuditTx(tx, actor, "delete", "document", slug, "Removeu o documento "+slug); err != nil {
		return err
	}
	return tx.Commit()
}

// Chapters returns all chapters with their ordered officers.
func (s *Store) Chapters() ([]Chapter, error) {
	rows, err := s.db.Query(
		`SELECT slug, acronym, name, state, logo, sort_order
		 FROM chapters
		 ORDER BY sort_order ASC, acronym ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Chapter, 0)
	for rows.Next() {
		var ch Chapter
		if err := rows.Scan(&ch.Slug, &ch.Acronym, &ch.Name, &ch.State, &ch.Logo, &ch.SortOrder); err != nil {
			return nil, err
		}
		ch.Officers = []Officer{}
		out = append(out, ch)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		offs, err := s.chapterOfficers(out[i].Slug)
		if err != nil {
			return nil, err
		}
		out[i].Officers = offs
	}
	return out, nil
}

// ChapterBySlug returns a single chapter with its officers.
func (s *Store) ChapterBySlug(slug string) (Chapter, error) {
	var ch Chapter
	err := s.db.QueryRow(
		`SELECT slug, acronym, name, state, logo, sort_order FROM chapters WHERE slug = ?`,
		slug,
	).Scan(&ch.Slug, &ch.Acronym, &ch.Name, &ch.State, &ch.Logo, &ch.SortOrder)
	if errors.Is(err, sql.ErrNoRows) {
		return Chapter{}, ErrNotFound
	}
	if err != nil {
		return Chapter{}, err
	}
	offs, err := s.chapterOfficers(ch.Slug)
	if err != nil {
		return Chapter{}, err
	}
	ch.Officers = offs
	return ch, nil
}

func (s *Store) chapterOfficers(slug string) ([]Officer, error) {
	rows, err := s.db.Query(
		`SELECT role, name FROM chapter_officers WHERE chapter_slug = ? ORDER BY sort_order ASC, id ASC`,
		slug,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	offs := make([]Officer, 0)
	for rows.Next() {
		var o Officer
		if err := rows.Scan(&o.Role, &o.Name); err != nil {
			return nil, err
		}
		offs = append(offs, o)
	}
	return offs, rows.Err()
}

// CreateChapter inserts a new chapter and its officers atomically.
func (s *Store) CreateChapter(ch Chapter, actor string) error {
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM chapters WHERE slug = ?`, ch.Slug).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return ErrConflict
	}

	if ch.SortOrder == 0 {
		var maxOrder sql.NullInt64
		_ = s.db.QueryRow(`SELECT MAX(sort_order) FROM chapters`).Scan(&maxOrder)
		ch.SortOrder = int(maxOrder.Int64) + 1
	}

	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`INSERT INTO chapters (slug, acronym, name, state, logo, sort_order, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ch.Slug, ch.Acronym, ch.Name, ch.State, ch.Logo, ch.SortOrder, now,
	); err != nil {
		return err
	}
	for idx, off := range ch.Officers {
		if _, err := tx.Exec(
			`INSERT INTO chapter_officers (chapter_slug, role, name, sort_order) VALUES (?, ?, ?, ?)`,
			ch.Slug, off.Role, off.Name, idx+1,
		); err != nil {
			return err
		}
	}
	if err := insertAuditTx(tx, actor, "create", "chapter", ch.Slug, "Criou o capítulo "+ch.Acronym); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateChapter updates a chapter and replaces its officers list atomically.
func (s *Store) UpdateChapter(slug string, ch Chapter, actor string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE chapters SET acronym = ?, name = ?, state = ?, logo = ?, sort_order = ?, updated_at = ? WHERE slug = ?`,
		ch.Acronym, ch.Name, ch.State, ch.Logo, ch.SortOrder, now, slug,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.Exec(`DELETE FROM chapter_officers WHERE chapter_slug = ?`, slug); err != nil {
		return err
	}
	for idx, off := range ch.Officers {
		if _, err := tx.Exec(
			`INSERT INTO chapter_officers (chapter_slug, role, name, sort_order) VALUES (?, ?, ?, ?)`,
			slug, off.Role, off.Name, idx+1,
		); err != nil {
			return err
		}
	}

	if err := insertAuditTx(tx, actor, "update", "chapter", slug, "Atualizou o capítulo "+ch.Acronym); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteChapter deletes a chapter and cascades to its officers.
func (s *Store) DeleteChapter(slug, actor string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`DELETE FROM chapters WHERE slug = ?`, slug)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	if err := insertAuditTx(tx, actor, "delete", "chapter", slug, "Removeu o capítulo "+slug); err != nil {
		return err
	}
	return tx.Commit()
}

// GetSettings returns the editable portal settings.
func (s *Store) GetSettings() (Settings, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return Settings{}, err
	}
	defer rows.Close()

	st := Settings{
		SupportEmail: s.cfg.SupportEmail,
		AccountURL:   s.cfg.AccountURL,
		WebsiteURL:   s.cfg.WebsiteURL,
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return Settings{}, err
		}
		switch k {
		case "support_email":
			st.SupportEmail = v
		case "account_url":
			st.AccountURL = v
		case "website_url":
			st.WebsiteURL = v
		}
	}
	return st, rows.Err()
}

// UpdateSettings updates editable portal settings and logs an audit entry.
func (s *Store) UpdateSettings(st Settings, actor string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	pairs := map[string]string{
		"support_email": st.SupportEmail,
		"account_url":   st.AccountURL,
		"website_url":   st.WebsiteURL,
	}
	for k, v := range pairs {
		if _, err := tx.Exec(
			`INSERT INTO settings (key, value) VALUES (?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			k, v,
		); err != nil {
			return err
		}
	}
	if err := insertAuditTx(tx, actor, "update", "settings", "global", "Atualizou as configurações do portal"); err != nil {
		return err
	}
	return tx.Commit()
}

// ListAuditLogs returns the most recent audit log entries.
func (s *Store) ListAuditLogs(limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id, username, action, entity_type, entity_slug, summary, created_at
		 FROM audit_logs ORDER BY id DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AuditLog, 0)
	for rows.Next() {
		var item AuditLog
		var ts string
		if err := rows.Scan(&item.ID, &item.Username, &item.Action, &item.EntityType, &item.EntitySlug, &item.Summary, &ts); err != nil {
			return nil, err
		}
		item.CreatedAt, _ = time.Parse(time.RFC3339, ts)
		out = append(out, item)
	}
	return out, rows.Err()
}

// Search performs accent-insensitive search across visible services, documents, and chapters.
func (s *Store) Search(query, kind string) ([]SearchResult, error) {
	q := normalizeText(query)
	k := normalizeText(kind)

	results := make([]SearchResult, 0)

	if k == "" || k == "servicos" || k == "servico" {
		services, err := s.Services("", "", "", false)
		if err != nil {
			return nil, err
		}
		for _, svc := range services {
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
		docs, err := s.Documents("", "", false)
		if err != nil {
			return nil, err
		}
		for _, doc := range docs {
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
		chapters, err := s.Chapters()
		if err != nil {
			return nil, err
		}
		for _, ch := range chapters {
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
					Summary:   ch.Name,
					Category:  "Capítulos",
					Badge:     badge,
					Route:     "/capitulos/" + ch.Slug,
				})
			}
		}
	}

	return results, nil
}

func insertAuditTx(tx *sql.Tx, username, action, entityType, entitySlug, summary string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := tx.Exec(
		`INSERT INTO audit_logs (username, action, entity_type, entity_slug, summary, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		username, action, entityType, entitySlug, summary, now,
	)
	return err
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
