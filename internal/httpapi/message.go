package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ktsoator/pigeon/internal/domain"
	"github.com/ktsoator/pigeon/internal/repository"
)

type MessageHandler struct {
	repo *repository.MessageRepository
}

func NewMessageHandler(repo *repository.MessageRepository) *MessageHandler {
	return &MessageHandler{repo: repo}
}

func (h *MessageHandler) RegisterRouter(routes *gin.RouterGroup) {
	routes.POST("", h.sendMessage)
	routes.GET("/:msgID", h.getMessage)
}

func (h *MessageHandler) sendMessage(c *gin.Context) {
	var request sendMessageRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "Invalid message request")
		return
	}

	ctx := c.Request.Context()
	messageID, status, err := h.repo.EnqueueMessage(ctx, request.TemplateID, request.To, request.TemplateData)
	if errors.Is(err, domain.ErrTemplateNotFound) {
		writeError(c, http.StatusNotFound, reasonTemplateNotFound, "Template not found")
		return
	}
	if err != nil {
		log.Printf("Enqueue message: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not enqueue message")
		return
	}

	c.JSON(http.StatusAccepted, messageStatusResponse{
		MessageID: messageID,
		Status:    status,
	})
}

func (h *MessageHandler) getMessage(c *gin.Context) {
	messageID := c.Param("msgID")
	if err := requestValidator.Var(messageID, "uuid_rfc4122"); err != nil {
		writeError(c, http.StatusBadRequest, reasonInvalidRequest, "msgID must be a valid UUID")
		return
	}

	storedID, status, err := h.repo.FindMessage(c.Request.Context(), messageID)
	if errors.Is(err, domain.ErrMessageNotFound) {
		writeError(c, http.StatusNotFound, reasonMessageNotFound, "Message not found")
		return
	}
	if err != nil {
		log.Printf("Get message: %v", err)
		writeError(c, http.StatusInternalServerError, reasonInternalError, "Could not query message")
		return
	}

	c.JSON(http.StatusOK, messageStatusResponse{
		MessageID: storedID,
		Status:    status,
	})
}
