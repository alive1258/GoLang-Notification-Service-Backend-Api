package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type TemplateHandler struct{ repo *postgres.TemplateRepo }

func NewTemplateHandler(repo *postgres.TemplateRepo) *TemplateHandler { return &TemplateHandler{repo: repo} }

func (h *TemplateHandler) Create(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	var t domain.NotificationTemplate
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	t.ID = uuid.New()
	t.OrganizationID = orgID
	if err := h.repo.Create(c.Request.Context(), &t); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.Created(c, t)
}

func (h *TemplateHandler) List(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	items, err := h.repo.List(c.Request.Context(), orgID, c.Query("channel"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, items)
}

func (h *TemplateHandler) Get(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, _ := uuid.Parse(c.Param("id"))
	t, err := h.repo.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	response.OK(c, t)
}

func (h *TemplateHandler) Update(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, _ := uuid.Parse(c.Param("id"))
	existing, err := h.repo.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	var patch domain.NotificationTemplate
	if err := c.ShouldBindJSON(&patch); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	existing.Subject, existing.Body, existing.BodyHTML, existing.Name = patch.Subject, patch.Body, patch.BodyHTML, patch.Name
	if err := h.repo.Update(c.Request.Context(), existing); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, existing)
}

func (h *TemplateHandler) Delete(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.repo.Delete(c.Request.Context(), orgID, id); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *TemplateHandler) Preview(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, _ := uuid.Parse(c.Param("id"))
	t, err := h.repo.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	var vars map[string]any
	_ = c.ShouldBindJSON(&vars)
	rendered := t.Body
	for k, v := range vars {
		s, _ := v.(string)
		rendered = replaceAll(rendered, "{{"+k+"}}", s)
		rendered = replaceAll(rendered, "{{ "+k+" }}", s)
	}
	response.OK(c, gin.H{"preview": rendered, "subject": t.Subject})
}

func replaceAll(s, old, new string) string {
	// small local helper to avoid extra imports elsewhere
	for {
		idx := indexOf(s, old)
		if idx < 0 {
			return s
		}
		s = s[:idx] + new + s[idx+len(old):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}