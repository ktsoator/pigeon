package httpapi

import "github.com/ktsoator/pigeon/internal/domain"

type createTemplateRequest struct {
	SourceID string `json:"sourceID"`
	Name     string `json:"name"`
	Subject  string `json:"subject"`
	Content  string `json:"content"`
	Channel  int16  `json:"channel"`
}

func (r createTemplateRequest) toDomain() domain.Template {
	return domain.Template{
		SourceID: r.SourceID,
		Name:     r.Name,
		Subject:  r.Subject,
		Content:  r.Content,
		Channel:  r.Channel,
	}
}

type createTemplateResponse struct {
	TemplateID string `json:"templateID"`
}

type updateTemplateRequest struct {
	SourceID *string `json:"sourceID"`
	Name     *string `json:"name"`
	Subject  *string `json:"subject"`
	Content  *string `json:"content"`
	Channel  *int16  `json:"channel"`
}

func (r updateTemplateRequest) hasChanges() bool {
	return r.SourceID != nil || r.Name != nil || r.Subject != nil ||
		r.Content != nil || r.Channel != nil
}

type templateResponse struct {
	TemplateID string `json:"templateID"`
	SourceID   string `json:"sourceID"`
	Name       string `json:"name"`
	Subject    string `json:"subject"`
	Content    string `json:"content"`
	Channel    int16  `json:"channel"`
	Status     int16  `json:"status"`
}
