package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ktsoator/pigeon/internal/domain"
	"github.com/ktsoator/pigeon/internal/repository"
)

type TemplateHandler struct {
	repo *repository.TemplateRepository
}

func NewTemplateHandler(repo *repository.TemplateRepository) *TemplateHandler {
	return &TemplateHandler{repo: repo}
}

func (h *TemplateHandler) RegisterRouter(routes *gin.RouterGroup) {
	routes.POST("", h.createTemplate)
	routes.GET("/:templateID", h.getTemplate)
	routes.PATCH("/:templateID", h.updateTemplate)
	routes.DELETE("/:templateID", h.deleteTemplate)
}

func (h *TemplateHandler) createTemplate(c *gin.Context) {
	var request createTemplateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "Invalid template")
		return
	}

	templateID, err := h.repo.CreateTemplate(c.Request.Context(), request.toDomain())
	if err != nil {
		log.Printf("Create template: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not save template")
		return
	}

	c.JSON(http.StatusCreated, createTemplateResponse{TemplateID: templateID})
}

func (h *TemplateHandler) getTemplate(c *gin.Context) {
	templateID := c.Param("templateID")
	record, err := h.repo.FindTemplate(c.Request.Context(), templateID)
	if errors.Is(err, domain.ErrTemplateNotFound) {
		writeError(c, http.StatusNotFound, reasonTemplateNotFound, "Template not found")
		return
	}
	if err != nil {
		log.Printf("Get template: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not query template")
		return
	}

	c.JSON(http.StatusOK, templateResponse(record))
}

func (h *TemplateHandler) updateTemplate(c *gin.Context) {
	templateID := c.Param("templateID")
	if err := requestValidator.Var(templateID, "uuid_rfc4122"); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "templateID must be a valid UUID")
		return
	}

	var request updateTemplateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "Invalid template update")
		return
	}
	if !request.hasChanges() {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "At least one template field is required")
		return
	}

	record, err := h.repo.UpdateTemplate(c.Request.Context(), templateID, domain.TemplateUpdate(request))
	if errors.Is(err, domain.ErrTemplateNotFound) {
		writeError(c, http.StatusNotFound, reasonTemplateNotFound, "Template not found")
		return
	}
	if err != nil {
		log.Printf("Update template: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not update template")
		return
	}

	c.JSON(http.StatusOK, templateResponse(record))
}

func (h *TemplateHandler) deleteTemplate(c *gin.Context) {
	templateID := c.Param("templateID")
	if err := requestValidator.Var(templateID, "uuid_rfc4122"); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "templateID must be a valid UUID")
		return
	}

	err := h.repo.DeleteTemplate(c.Request.Context(), templateID)
	switch {
	case errors.Is(err, domain.ErrTemplateNotFound):
		writeError(c, http.StatusNotFound, reasonTemplateNotFound, "Template not found")
	case errors.Is(err, domain.ErrTemplateInUse):
		writeError(c, http.StatusConflict, reasonTemplateInUse, "Template is referenced by messages")
	case err != nil:
		log.Printf("Delete template: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not delete template")
	default:
		c.Status(http.StatusNoContent)
	}
}
