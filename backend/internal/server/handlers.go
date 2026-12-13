package server

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ieee-iff-campos/hub/internal/auth"
	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/store"
)

type Handler struct {
	cfg           config.Config
	store         *store.Store
	authenticator auth.Authenticator
	sessions      *auth.SessionManager
	limiter       *auth.RateLimiter
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

func (h *Handler) Bootstrap(c *gin.Context) {
	svcs, err := h.store.Services("", "", "", false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar serviços"})
		return
	}
	docs, err := h.store.Documents("", "", false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar documentos"})
		return
	}
	chapters, err := h.store.Chapters()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar capítulos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"config":    h.store.PublicConfig(),
		"services":  svcs,
		"documents": docs,
		"chapters":  chapters,
	})
}

func (h *Handler) ListServices(c *gin.Context) {
	svcs, err := h.store.Services(c.Query("q"), c.Query("categoria"), c.Query("grupo"), false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar serviços"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": svcs})
}

func (h *Handler) GetService(c *gin.Context) {
	svc, bodyHTML, err := h.store.ServiceBySlug(c.Param("slug"), false)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Serviço não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar serviço"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"service":  svc,
		"bodyHtml": bodyHTML,
	})
}

func (h *Handler) ListDocuments(c *gin.Context) {
	docs, err := h.store.Documents(c.Query("q"), c.Query("categoria"), false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar documentos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": docs})
}

func (h *Handler) GetDocument(c *gin.Context) {
	doc, bodyHTML, err := h.store.DocumentBySlug(c.Param("slug"), false)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Documento não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar documento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"document": doc,
		"bodyHtml": bodyHTML,
	})
}

func (h *Handler) ListChapters(c *gin.Context) {
	chapters, err := h.store.Chapters()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar capítulos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": chapters})
}

func (h *Handler) GetChapter(c *gin.Context) {
	ch, err := h.store.ChapterBySlug(c.Param("slug"))
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Capítulo não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar capítulo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"chapter": ch})
}

func (h *Handler) Search(c *gin.Context) {
	q := c.Query("q")
	tipo := c.Query("tipo")
	results, err := h.store.Search(q, tipo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"query":   q,
		"results": results,
	})
}

func (h *Handler) RedirectService(c *gin.Context) {
	svc, _, err := h.store.ServiceBySlug(c.Param("slug"), false)
	if errors.Is(err, store.ErrNotFound) {
		c.Redirect(http.StatusFound, "/servicos")
		return
	}
	if err != nil {
		c.Redirect(http.StatusFound, "/servicos")
		return
	}
	if svc.TargetURL != "" {
		c.Redirect(http.StatusFound, svc.TargetURL)
		return
	}
	c.Redirect(http.StatusFound, "/servicos/"+svc.Slug)
}

func (h *Handler) RedirectAccount(c *gin.Context) {
	pub := h.store.PublicConfig()
	if pub.AccountURL != "" {
		c.Redirect(http.StatusFound, pub.AccountURL)
		return
	}
	c.Redirect(http.StatusFound, "/servicos/conta")
}

func (h *Handler) RedirectRepositories(c *gin.Context) {
	svc, _, err := h.store.ServiceBySlug("repositorios", false)
	if err == nil && svc.TargetURL != "" {
		c.Redirect(http.StatusFound, svc.TargetURL)
		return
	}
	c.Redirect(http.StatusFound, "/servicos/repositorios")
}
