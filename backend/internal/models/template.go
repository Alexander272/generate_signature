package models

import (
	"time"

	"github.com/google/uuid"
)

type Template struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Blocks      []TemplateBlock `json:"blocks" db:"blocks"`
	// DefaultValues — общие значения полей шаблона (обычно company-*:
	// название компании, сайт, логотип), заполняемые один раз на шаблоне.
	// При рендере подмешиваются под значения строки: отсутствующее или
	// пустое значение в строке берётся отсюда, непустое — побеждает.
	// Ключи соответствуют ключам полей (builder.PredefinedFields).
	DefaultValues map[string]any `json:"defaultValues,omitempty" db:"default_values"`
	IsActive      bool           `json:"isActive" db:"is_active"`
	CreatedAt     time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time      `json:"updatedAt" db:"updated_at"`
}
