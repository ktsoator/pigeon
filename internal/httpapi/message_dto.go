package httpapi

type sendMessageRequest struct {
	To           string            `json:"to"`
	TemplateID   string            `json:"templateID"`
	TemplateData map[string]string `json:"templateData"`
}

type messageStatusResponse struct {
	MessageID string `json:"msgID"`
	Status    string `json:"status"`
}
