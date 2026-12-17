package models

// Общие DTO ответов API. Соответствуют components.responses и schemas предпросмотра в openapi.yaml.

// ErrorResponse — единый формат ошибки.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody — тело ошибки.
type ErrorBody struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Коды ошибок API.
const (
	ErrCodeValidation      = "validation_error"
	ErrCodeNotFound        = "not_found"
	ErrCodeUnauthorized    = "unauthorized"
	ErrCodeTemplateChanged = "template_changed"
	ErrCodeInvalidCSV      = "invalid_csv"
	ErrCodeExportExpired   = "export_expired"
)

// PaginationMeta — метаданные пагинации.
type PaginationMeta struct {
	Total   int `json:"total"`
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

// PreviewItem — одна подпись в сетке предпросмотра (schemas.PreviewItem).
type PreviewItem struct {
	RowIndex int             `json:"row_index"` // индекс строки данных (0-based)
	HTML     string          `json:"html"`
	Warnings []RenderWarning `json:"warnings"`
}

// RenderWarning — предупреждение при рендере (schemas.RenderWarning).
type RenderWarning struct {
	Variable string `json:"variable,omitempty"`
	Type     string `json:"type"` // константы Warning*
	Message  string `json:"message,omitempty"`
}

// ValidationReport — отчёт валидации набора данных (schemas.ValidationReport).
type ValidationReport struct {
	TotalRows int               `json:"total_rows"`
	ValidRows int               `json:"valid_rows"`
	Errors    []ValidationError `json:"errors"`
}

// ValidationError — ошибка валидации строки (schemas.ValidationReport.errors).
type ValidationError struct {
	Row      int    `json:"row"`
	Variable string `json:"variable"`
	Error    string `json:"error"` // константы ErrorInvalid*
}
