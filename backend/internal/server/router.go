package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ieee-iff-campos/hub/internal/auth"
	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/store"
)

// NewRouter builds the Gin engine with public API, admin API, redirects, security headers, and SPA static serving.
func NewRouter(cfg config.Config, st *store.Store, authenticator auth.Authenticator) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders())
	_ = r.SetTrustedProxies(nil)

	h := &Handler{
		cfg:           cfg,
		store:         st,
		authenticator: authenticator,
		sessions:      auth.NewSessionManager(st.DB()),
		limiter:       auth.NewRateLimiter(10, 5*time.Minute),
	}

	r.GET("/healthz", h.Health)
	r.GET("/actuator/health", h.Health)

	api := r.Group("/api/v1")
	{
		api.GET("/bootstrap", h.Bootstrap)
		api.GET("/services", h.ListServices)
		api.GET("/services/:slug", h.GetService)
		api.GET("/documents", h.ListDocuments)
		api.GET("/documents/:slug", h.GetDocument)
		api.GET("/chapters", h.ListChapters)
		api.GET("/chapters/:slug", h.GetChapter)
		api.GET("/search", h.Search)

		admin := api.Group("/admin")
		{
			admin.POST("/login", h.AdminLogin)

			protected := admin.Group("")
			protected.Use(h.RequireAdminSession())
			{
				protected.GET("/me", h.AdminMe)
				protected.POST("/logout", h.AdminLogout)

				protected.GET("/services", h.AdminListServices)
				protected.GET("/services/:slug", h.AdminGetService)
				protected.POST("/services", h.AdminCreateService)
				protected.PUT("/services/reorder", h.AdminReorderServices)
				protected.PUT("/services/:slug", h.AdminUpdateService)
				protected.DELETE("/services/:slug", h.AdminDeleteService)

				protected.GET("/documents", h.AdminListDocuments)
				protected.GET("/documents/:slug", h.AdminGetDocument)
				protected.POST("/documents", h.AdminCreateDocument)
				protected.PUT("/documents/:slug", h.AdminUpdateDocument)
				protected.DELETE("/documents/:slug", h.AdminDeleteDocument)

				protected.GET("/chapters", h.AdminListChapters)
				protected.POST("/chapters", h.AdminCreateChapter)
				protected.PUT("/chapters/:slug", h.AdminUpdateChapter)
				protected.DELETE("/chapters/:slug", h.AdminDeleteChapter)

				protected.GET("/settings", h.AdminGetSettings)
				protected.PUT("/settings", h.AdminUpdateSettings)

				protected.GET("/audit", h.AdminListAuditLogs)
				protected.POST("/preview-markdown", h.AdminPreviewMarkdown)
			}
		}
	}

	r.GET("/acessar/:slug", h.RedirectService)
	r.GET("/minha-conta", h.RedirectAccount)
	r.GET("/repositorios", h.RedirectRepositories)
	r.GET("/projetos", h.RedirectRepositories)
	r.GET("/projetos/:slug", h.RedirectRepositories)

	r.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Recurso da API não encontrado"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		serveStaticOrSPA(c, cfg.StaticDir, reqPath)
	})

	return r
}

func serveStaticOrSPA(c *gin.Context, staticDir, reqPath string) {
	if staticDir == "" {
		c.Status(http.StatusNotFound)
		return
	}

	absRoot, err := filepath.Abs(staticDir)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	cleaned := filepath.Clean(strings.TrimPrefix(reqPath, "/"))
	if cleaned == "." || cleaned == "" {
		serveIndex(c, absRoot)
		return
	}

	candidate := filepath.Join(absRoot, cleaned)
	rel, err := filepath.Rel(absRoot, candidate)
	if err != nil || strings.HasPrefix(rel, "..") {
		c.Status(http.StatusForbidden)
		return
	}

	info, err := os.Stat(candidate)
	if err == nil && !info.IsDir() {
		if strings.HasPrefix(reqPath, "/assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "public, max-age=3600")
		}
		c.File(candidate)
		return
	}

	// SPA fallback for Vue Router history mode
	serveIndex(c, absRoot)
}

func serveIndex(c *gin.Context, absRoot string) {
	indexPath := filepath.Join(absRoot, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		c.String(http.StatusNotFound, "Frontend bundle not found")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.File(indexPath)
}
