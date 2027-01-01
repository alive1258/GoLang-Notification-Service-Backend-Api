package dto

type CreateTemplateRequest struct {
	Code      string   `json:"code" binding:"required"`
	Name      string   `json:"name"`
	Channel   string   `json:"channel" binding:"required,oneof=email sms push in_app"`
	Locale    string   `json:"locale"`
	Subject   string   `json:"subject"`
	Body      string   `json:"body" binding:"required"`
	BodyHTML  string   `json:"body_html"`
	Variables []string `json:"variables"`
}

type PreviewTemplateRequest struct {
	Variables map[string]any `json:"variables"`
}

type PreviewTemplateResponse struct {
	Subject string `json:"subject"`
	Preview string `json:"preview"`
}