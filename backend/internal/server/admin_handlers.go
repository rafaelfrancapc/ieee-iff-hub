package server

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ieee-iff-campos/hub/internal/auth"
	"github.com/ieee-iff-campos/hub/internal/catalog"
	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/store"
)

const ctxSessionKey = "admin_session"

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9-]+$`)
	logoPattern = regexp.MustCompile(`^[a-zA-Z0-9-]+\.(png|webp|svg|jpg)$`)
)

func (h *Handler) RequireAdminSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(auth.SessionCookieName)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sessão administrativa necessária"})
			return
		}
		sess, ok := h.sessions.Validate(token)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sessão expirada ou inválida"})
			return
		}

		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions {
			csrfHeader := c.GetHeader("X-CSRF-Token")
			if subtle.ConstantTimeCompare([]byte(csrfHeader), []byte(sess.CSRFToken)) != 1 {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Token CSRF inválido"})
				return
			}
		}

		c.Set(ctxSessionKey, sess)
		c.Next()
	}
}

func currentSession(c *gin.Context) auth.Session {
	v, _ := c.Get(ctxSessionKey)
	s, _ := v.(auth.Session)
	return s
}

func (h *Handler) setSessionCookie(c *gin.Context, token string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(auth.SessionCookieName, token, maxAge, "/", "", h.cfg.CookieSecure, true)
}

func (h *Handler) AdminLogin(c *gin.Context) {
	if !h.limiter.Allow(c.ClientIP()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Muitas tentativas de login. Aguarde alguns minutos."})
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informe usuário e senha"})
		return
	}

	ident, err := h.authenticator.Authenticate(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrNotConfigured):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Autenticação administrativa não configurada no servidor"})
		case errors.Is(err, auth.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário ou senha inválidos"})
		case errors.Is(err, auth.ErrNotAuthorized):
			c.JSON(http.StatusForbidden, gin.H{"error": "Sua conta não possui permissão para administrar o portal"})
		default:
			c.JSON(http.StatusBadGateway, gin.H{"error": "Não foi possível validar suas credenciais no Portal de Contas"})
		}
		return
	}

	rawToken, csrfToken, err := h.sessions.Create(ident.Username, ident.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao iniciar sessão"})
		return
	}
	h.setSessionCookie(c, rawToken, 8*3600)
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"username":    ident.Username,
			"displayName": ident.DisplayName,
		},
		"csrfToken": csrfToken,
	})
}

func (h *Handler) AdminMe(c *gin.Context) {
	sess := currentSession(c)
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"username":    sess.Username,
			"displayName": sess.DisplayName,
		},
		"csrfToken": sess.CSRFToken,
	})
}

func (h *Handler) AdminLogout(c *gin.Context) {
	if token, err := c.Cookie(auth.SessionCookieName); err == nil && token != "" {
		_ = h.sessions.Delete(token)
	}
	h.setSessionCookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminListServices(c *gin.Context) {
	svcs, err := h.store.Services("", "", "", true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar serviços"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": svcs})
}

func (h *Handler) AdminGetService(c *gin.Context) {
	svc, bodyHTML, err := h.store.ServiceBySlug(c.Param("slug"), true)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Serviço não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar serviço"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"service": svc, "bodyHtml": bodyHTML})
}

func (h *Handler) AdminCreateService(c *gin.Context) {
	var svc store.Service
	if err := c.ShouldBindJSON(&svc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	if err := validateServiceInput(&svc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.CreateService(svc, currentSession(c).Username)
	if errors.Is(err, store.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "Já existe um serviço com este slug"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar serviço"})
		return
	}
	created, _, _ := h.store.ServiceBySlug(svc.Slug, true)
	c.JSON(http.StatusCreated, gin.H{"service": created})
}

func (h *Handler) AdminUpdateService(c *gin.Context) {
	slug := c.Param("slug")
	var svc store.Service
	if err := c.ShouldBindJSON(&svc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	svc.Slug = slug
	if err := validateServiceInput(&svc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.UpdateService(slug, svc, currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Serviço não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar serviço"})
		return
	}
	updated, _, _ := h.store.ServiceBySlug(slug, true)
	c.JSON(http.StatusOK, gin.H{"service": updated})
}

func (h *Handler) AdminDeleteService(c *gin.Context) {
	err := h.store.DeleteService(c.Param("slug"), currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Serviço não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao remover serviço"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminReorderServices(c *gin.Context) {
	var req struct {
		Slugs []string `json:"slugs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Slugs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lista de slugs inválida"})
		return
	}
	if err := h.store.ReorderServices(req.Slugs, currentSession(c).Username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao reordenar serviços"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminListDocuments(c *gin.Context) {
	docs, err := h.store.Documents("", "", true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar documentos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": docs})
}

func (h *Handler) AdminGetDocument(c *gin.Context) {
	doc, bodyHTML, err := h.store.DocumentBySlug(c.Param("slug"), true)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Documento não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar documento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"document": doc, "bodyHtml": bodyHTML})
}

func (h *Handler) AdminCreateDocument(c *gin.Context) {
	var doc store.Document
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	if err := validateDocumentInput(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.CreateDocument(doc, currentSession(c).Username)
	if errors.Is(err, store.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "Já existe um documento com este slug"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar documento"})
		return
	}
	created, _, _ := h.store.DocumentBySlug(doc.Slug, true)
	c.JSON(http.StatusCreated, gin.H{"document": created})
}

func (h *Handler) AdminUpdateDocument(c *gin.Context) {
	slug := c.Param("slug")
	var doc store.Document
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	doc.Slug = slug
	if err := validateDocumentInput(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.UpdateDocument(slug, doc, currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Documento não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar documento"})
		return
	}
	updated, _, _ := h.store.DocumentBySlug(slug, true)
	c.JSON(http.StatusOK, gin.H{"document": updated})
}

func (h *Handler) AdminDeleteDocument(c *gin.Context) {
	err := h.store.DeleteDocument(c.Param("slug"), currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Documento não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao remover documento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminListChapters(c *gin.Context) {
	chapters, err := h.store.Chapters()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar capítulos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": chapters})
}

func (h *Handler) AdminCreateChapter(c *gin.Context) {
	var ch store.Chapter
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	if err := validateChapterInput(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.CreateChapter(ch, currentSession(c).Username)
	if errors.Is(err, store.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "Já existe um capítulo com este slug"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar capítulo"})
		return
	}
	created, _ := h.store.ChapterBySlug(ch.Slug)
	c.JSON(http.StatusCreated, gin.H{"chapter": created})
}

func (h *Handler) AdminUpdateChapter(c *gin.Context) {
	slug := c.Param("slug")
	var ch store.Chapter
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	ch.Slug = slug
	if err := validateChapterInput(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.store.UpdateChapter(slug, ch, currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Capítulo não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar capítulo"})
		return
	}
	updated, _ := h.store.ChapterBySlug(slug)
	c.JSON(http.StatusOK, gin.H{"chapter": updated})
}

func (h *Handler) AdminDeleteChapter(c *gin.Context) {
	err := h.store.DeleteChapter(c.Param("slug"), currentSession(c).Username)
	if errors.Is(err, store.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Capítulo não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao remover capítulo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminGetSettings(c *gin.Context) {
	st, err := h.store.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar configurações"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": st})
}

func (h *Handler) AdminUpdateSettings(c *gin.Context) {
	var st store.Settings
	if err := c.ShouldBindJSON(&st); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}
	st.SupportEmail = strings.TrimSpace(st.SupportEmail)
	if err := config.ValidateEmail(st.SupportEmail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var err error
	if st.AccountURL, err = config.ValidateURL("Portal de Contas", st.AccountURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if st.WebsiteURL, err = config.ValidateURL("Site institucional", st.WebsiteURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.store.UpdateSettings(st, currentSession(c).Username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar configurações"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"settings": st})
}

func (h *Handler) AdminListAuditLogs(c *gin.Context) {
	logs, err := h.store.ListAuditLogs(100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar histórico"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": logs})
}

func (h *Handler) AdminPreviewMarkdown(c *gin.Context) {
	var req struct {
		Markdown string `json:"markdown"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Conteúdo inválido"})
		return
	}
	html, err := catalog.RenderMarkdown(req.Markdown)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao renderizar Markdown"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": html})
}

func validateServiceInput(svc *store.Service) error {
	svc.Slug = strings.TrimSpace(svc.Slug)
	svc.Title = strings.TrimSpace(svc.Title)
	svc.Summary = strings.TrimSpace(svc.Summary)
	svc.Category = strings.TrimSpace(svc.Category)
	if !slugPattern.MatchString(svc.Slug) {
		return errors.New("slug deve conter apenas letras minúsculas, números e hífens")
	}
	if svc.Title == "" || svc.Summary == "" {
		return errors.New("título e descrição são obrigatórios")
	}
	if svc.Category == "" {
		svc.Category = "Serviços"
	}
	switch svc.Group {
	case "membros", "infraestrutura", "modulos":
	default:
		svc.Group = "membros"
	}
	switch svc.StateTone {
	case "active", "restricted", "planned":
	default:
		svc.StateTone = "active"
	}
	if svc.Icon == "" {
		svc.Icon = "docs"
	}
	var err error
	svc.TargetURL, err = config.ValidateURL("Endereço do serviço", svc.TargetURL)
	return err
}

func validateDocumentInput(doc *store.Document) error {
	doc.Slug = strings.TrimSpace(doc.Slug)
	doc.Title = strings.TrimSpace(doc.Title)
	doc.Summary = strings.TrimSpace(doc.Summary)
	doc.Category = strings.TrimSpace(doc.Category)
	if !slugPattern.MatchString(doc.Slug) {
		return errors.New("slug deve conter apenas letras minúsculas, números e hífens")
	}
	if doc.Title == "" || doc.Summary == "" {
		return errors.New("título e resumo são obrigatórios")
	}
	if doc.Category == "" {
		doc.Category = "Acesso"
	}
	if doc.State == "" {
		doc.State = "Guia de acesso"
	}
	if doc.Access == "" {
		doc.Access = "Público"
	}
	return nil
}

func validateChapterInput(ch *store.Chapter) error {
	ch.Slug = strings.TrimSpace(ch.Slug)
	ch.Acronym = strings.TrimSpace(ch.Acronym)
	ch.Name = strings.TrimSpace(ch.Name)
	ch.Logo = strings.TrimSpace(ch.Logo)
	if !slugPattern.MatchString(ch.Slug) {
		return errors.New("slug deve conter apenas letras minúsculas, números e hífens")
	}
	if ch.Acronym == "" || ch.Name == "" {
		return errors.New("sigla e nome do capítulo são obrigatórios")
	}
	if !logoPattern.MatchString(ch.Logo) {
		return errors.New("arquivo de logo inválido")
	}
	cleanOfficers := make([]store.Officer, 0, len(ch.Officers))
	for _, o := range ch.Officers {
		r := strings.TrimSpace(o.Role)
		n := strings.TrimSpace(o.Name)
		if r != "" && n != "" {
			cleanOfficers = append(cleanOfficers, store.Officer{Role: r, Name: n})
		}
	}
	ch.Officers = cleanOfficers
	return nil
}
