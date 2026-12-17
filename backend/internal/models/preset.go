package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Модели пресетов (библиотеки готовых блоков). Соответствуют schemas Preset* в openapi.yaml.

// PresetSummary — карточка пресета для каталога.
type PresetSummary struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	Name          string     `json:"name" db:"name"`
	Category      string     `json:"category" db:"category"`
	Layout        string     `json:"layout" db:"layout"` // константы Layout*
	IsBuiltin     bool       `json:"is_builtin" db:"is_builtin"`
	PreviewHTML   string     `json:"preview_html" db:"preview_html"`     // миниатюра для каталога
	VariablesUsed StringList `json:"variables_used" db:"variables_used"` // переменные, которые использует блок
	UpdatedAt     time.Time  `json:"updated_at,omitempty" db:"updated_at"`
}

// Preset — полная структура пресета.
type Preset struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	Name          string     `json:"name" db:"name"`
	Category      string     `json:"category" db:"category"`
	Layout        string     `json:"layout" db:"layout"` // константы Layout*
	IsBuiltin     bool       `json:"is_builtin" db:"is_builtin"`
	PreviewHTML   string     `json:"preview_html" db:"preview_html"`
	VariablesUsed StringList `json:"variables_used" db:"variables_used"`
	Structure     Block      `json:"structure" db:"structure"`                   // атомы, ячейки, стили — см. structure.go
	HTMLArtifact  string     `json:"html_artifact,omitempty" db:"html_artifact"` // HTML-артефакт из MJML (build-time)
	Condition     *Condition `json:"condition,omitempty" db:"condition"`         // встроенное условие видимости
	OwnerID       *uuid.UUID `json:"owner_id,omitempty" db:"owner_id"`           // для пользовательских пресетов (v1.1+, конструктор)
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// Validate — структурная проверка пресета.
func (p *Preset) Validate() error {
	if p.ID == uuid.Nil {
		return fmt.Errorf("preset.id is required")
	}
	if p.Name == "" {
		return fmt.Errorf("preset.name is required")
	}
	switch p.Layout {
	case LayoutVertical, LayoutHorizontal, LayoutColumns:
	default:
		return fmt.Errorf("preset.layout %q is not valid (vertical|horizontal|columns)", p.Layout)
	}
	return nil
}
