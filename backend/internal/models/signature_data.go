package models

import (
	"time"

	"github.com/google/uuid"
)

// SignatureData — сохранённый набор заполненных значений полей подписи
// (один профиль/строка). Заполняется пользователем один раз, чтобы не
// вводить те же данные при каждой генерации: ключи Values соответствуют
// ключам полей шаблона (builder.PredefinedFields / TemplateFields).
type SignatureData struct {
	ID         uuid.UUID      `json:"id" db:"id"`
	TemplateID *uuid.UUID     `json:"templateId,omitempty" db:"template_id"`
	Name       string         `json:"name" db:"name"`
	Values     map[string]any `json:"values" db:"values"`
	CreatedAt  time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time      `json:"updatedAt" db:"updated_at"`
}
