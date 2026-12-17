package httpapi

import "github.com/gin-gonic/gin"

const (
	reasonInvalidRequest   = "InvalidRequest"
	reasonTemplateNotFound = "TemplateNotFound"
	reasonTemplateInUse    = "TemplateInUse"
	reasonMessageNotFound  = "MessageNotFound"
	reasonInternalError    = "InternalError"
)

type errorResponse struct {
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, status int, reason, message string) {
	c.JSON(status, errorResponse{Reason: reason, Message: message})
}
