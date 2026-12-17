package models

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Модели задач массовой генерации. Соответствуют schemas Generation* в openapi.yaml.

// RawData — набор данных для генерации (schemas.RawData). Хранится как jsonb.
type RawData struct {
	Headers []string   `json:"headers"` // заголовки колонок
	Rows    [][]string `json:"rows"`    // строки данных (значения в порядке заголовков)
}

// Scan implements sql.Scanner.
func (r *RawData) Scan(src any) error {
	if src == nil {
		*r = RawData{}
		return nil
	}
	return JSONScan(src, r)
}

// Value implements driver.Valuer.
func (r RawData) Value() (driver.Value, error) {
	return JSONValue(r)
}

// Validate — структурная проверка набора данных (лимиты — из constants.go).
func (r *RawData) Validate() error {
	if len(r.Headers) == 0 {
		return fmt.Errorf("raw_data.headers is required")
	}
	if r.Rows == nil {
		r.Rows = [][]string{}
	}
	if len(r.Rows) > LimitCSVRows {
		return fmt.Errorf("raw_data.rows exceeds limit: %d > %d", len(r.Rows), LimitCSVRows)
	}
	for i, row := range r.Rows {
		if len(row) != len(r.Headers) {
			return fmt.Errorf("raw_data.rows[%d] has %d columns, expected %d", i, len(row), len(r.Headers))
		}
	}
	return nil
}

// Mapping — сопоставление переменных шаблона с колонками CSV (jsonb).
// Ключ — переменная, значение — имя колонки.
type Mapping map[string]string

// Scan implements sql.Scanner.
func (m *Mapping) Scan(src any) error {
	if src == nil {
		*m = Mapping{}
		return nil
	}
	return JSONScan(src, m)
}

// Value implements driver.Valuer.
func (m Mapping) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	return JSONValue(map[string]string(m))
}

// GlobalOverrides — переопределение глобальных переменных для задачи (jsonb).
type GlobalOverrides map[string]string

// Scan implements sql.Scanner.
func (g *GlobalOverrides) Scan(src any) error {
	if src == nil {
		*g = GlobalOverrides{}
		return nil
	}
	return JSONScan(src, g)
}

// Value implements driver.Valuer.
func (g GlobalOverrides) Value() (driver.Value, error) {
	if g == nil {
		return "{}", nil
	}
	return JSONValue(map[string]string(g))
}

// Generation — задача генерации (автоматизация).
// В MVP ссылается на актуальный шаблон; при его изменении после создания задачи
// LastTemplateUpdatedAt используется для предупреждения «шаблон изменился».
type Generation struct {
	ID                    uuid.UUID       `json:"id" db:"id"`
	UserID                uuid.UUID       `json:"-" db:"user_id"` // владелец (ставится серверно из токена)
	TemplateID            uuid.UUID       `json:"template_id" db:"template_id"`
	Name                  string          `json:"name" db:"name"`
	RawData               RawData         `json:"raw_data" db:"raw_data"`
	Mapping               Mapping         `json:"mapping" db:"mapping"`
	GlobalOverrides       GlobalOverrides `json:"global_overrides" db:"global_overrides"`
	Status                string          `json:"status" db:"status"` // константы Status*
	RowsCount             int             `json:"rows_count" db:"rows_count"`
	LastGeneratedAt       *time.Time      `json:"last_generated_at,omitempty" db:"last_generated_at"`
	LastTemplateUpdatedAt *time.Time      `json:"last_template_updated_at,omitempty" db:"last_template_updated_at"`
	CreatedAt             time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at" db:"updated_at"`

	// Непостоянное поле (для API-ответов, в БД не хранится).
	TemplateName string `json:"template_name,omitempty" db:"-"`
}

// Validate — структурная проверка задачи генерации.
func (g *Generation) Validate() error {
	if g.ID == uuid.Nil {
		return fmt.Errorf("generation.id is required")
	}
	if g.UserID == uuid.Nil {
		return fmt.Errorf("generation.user_id is required")
	}
	if g.TemplateID == uuid.Nil {
		return fmt.Errorf("generation.template_id is required")
	}
	if g.Name == "" {
		return fmt.Errorf("generation.name is required")
	}
	if err := g.RawData.Validate(); err != nil {
		return err
	}
	if len(g.Mapping) == 0 {
		return fmt.Errorf("generation.mapping is required")
	}
	return nil
}

// GenerationSummary — краткое представление задачи для списка.
type GenerationSummary struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	Name            string     `json:"name" db:"name"`
	TemplateID      uuid.UUID  `json:"template_id" db:"template_id"`
	TemplateName    string     `json:"template_name" db:"template_name"`
	Status          string     `json:"status" db:"status"`
	RowsCount       int        `json:"rows_count" db:"rows_count"`
	LastGeneratedAt *time.Time `json:"last_generated_at,omitempty" db:"last_generated_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

// GenerationCreate — входные данные создания задачи (schemas.GenerationCreate).
type GenerationCreate struct {
	Name            string          `json:"name"`
	TemplateID      uuid.UUID       `json:"template_id"`
	RawData         RawData         `json:"raw_data"`
	Mapping         Mapping         `json:"mapping"`
	GlobalOverrides GlobalOverrides `json:"global_overrides,omitempty"`
}

// GenerationUpdate — входные данные обновления задачи (schemas.GenerationUpdate).
type GenerationUpdate struct {
	Name            *string         `json:"name,omitempty"`
	RawData         *RawData        `json:"raw_data,omitempty"`
	Mapping         Mapping         `json:"mapping,omitempty"`
	GlobalOverrides GlobalOverrides `json:"global_overrides,omitempty"`
}
