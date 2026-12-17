package models

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Модели экспорта результатов генерации. Соответствуют schemas Export в openapi.yaml.

// ExportError — ошибка конкретной строки при генерации.
type ExportError struct {
	Row      int    `json:"row"`
	Error    string `json:"error"`              // константы ErrorInvalid*
	Variable string `json:"variable,omitempty"` //
}

// ExportErrorList — лог ошибок экспорта (jsonb-колонка).
type ExportErrorList []ExportError

// Scan implements sql.Scanner.
func (e *ExportErrorList) Scan(src any) error {
	if src == nil {
		*e = ExportErrorList{}
		return nil
	}
	return JSONScan(src, e)
}

// Value implements driver.Valuer.
func (e ExportErrorList) Value() (driver.Value, error) {
	if e == nil {
		e = ExportErrorList{}
	}
	return JSONValue(e)
}

// Export — результат генерации (в MVP только html_zip).
type Export struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	GenerationID uuid.UUID       `json:"-" db:"generation_id"`         // принадлежит задаче
	ExportType   string          `json:"export_type" db:"export_type"` // константы ExportType*
	FilePath     string          `json:"file_path" db:"file_path"`
	FileSize     int64           `json:"file_size" db:"file_size"`
	FilesCount   int             `json:"files_count" db:"files_count"`
	Status       string          `json:"status" db:"status"` // константы Export*
	ErrorLog     ExportErrorList `json:"error_log" db:"error_log"`
	ExpiresAt    *time.Time      `json:"expires_at,omitempty" db:"expires_at"` // TTL: 7 дней
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

// Validate — структурная проверка экспорта.
func (e *Export) Validate() error {
	if e.ID == uuid.Nil {
		return fmt.Errorf("export.id is required")
	}
	if e.GenerationID == uuid.Nil {
		return fmt.Errorf("export.generation_id is required")
	}
	if e.ExportType != ExportTypeHTMLZip {
		return fmt.Errorf("export.export_type %q is not valid (html_zip)", e.ExportType)
	}
	switch e.Status {
	case ExportPending, ExportProcessing, ExportCompleted, ExportFailed:
	default:
		return fmt.Errorf("export.status %q is not valid", e.Status)
	}
	return nil
}
