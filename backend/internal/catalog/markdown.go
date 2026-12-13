package catalog

import (
	"bytes"
	"embed"
	"fmt"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed data/catalogo.yml data/content/*.md
var embeddedData embed.FS

var safeFilenamePattern = regexp.MustCompile(`^[a-z0-9-]+\.md$`)

type markdownRenderer struct {
	md     goldmark.Markdown
	policy *bluemonday.Policy
}

func newMarkdownRenderer() *markdownRenderer {
	md := goldmark.New(
		goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.Linkify),
	)
	policy := bluemonday.UGCPolicy()
	policy.RequireNoFollowOnLinks(false)
	return &markdownRenderer{
		md:     md,
		policy: policy,
	}
}

func (r *markdownRenderer) renderFile(filename string) (string, error) {
	if filename == "" {
		return "", nil
	}
	if !safeFilenamePattern.MatchString(filename) {
		return "", fmt.Errorf("nome de documento inválido: %q", filename)
	}
	raw, err := embeddedData.ReadFile("data/content/" + filename)
	if err != nil {
		return "", fmt.Errorf("não foi possível ler o documento %q: %w", filename, err)
	}
	return r.renderBytes(raw)
}

func (r *markdownRenderer) renderBytes(src []byte) (string, error) {
	var buf bytes.Buffer
	if err := r.md.Convert(src, &buf); err != nil {
		return "", err
	}
	return r.policy.Sanitize(buf.String()), nil
}

// RenderMarkdown converts untrusted Markdown to sanitized HTML using goldmark and bluemonday.
func RenderMarkdown(src string) (string, error) {
	return newMarkdownRenderer().renderBytes([]byte(src))
}

// ReadEmbeddedMarkdown returns the raw embedded Markdown source for a given filename.
func ReadEmbeddedMarkdown(filename string) (string, error) {
	if filename == "" {
		return "", nil
	}
	if !safeFilenamePattern.MatchString(filename) {
		return "", fmt.Errorf("nome de documento inválido: %q", filename)
	}
	raw, err := embeddedData.ReadFile("data/content/" + filename)
	if err != nil {
		return "", fmt.Errorf("não foi possível ler o documento %q: %w", filename, err)
	}
	return string(raw), nil
}

// ReadEmbeddedCatalogBytes returns the raw bytes of data/catalogo.yml.
func ReadEmbeddedCatalogBytes() ([]byte, error) {
	return embeddedData.ReadFile("data/catalogo.yml")
}
