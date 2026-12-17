package models

import (
	"database/sql/driver"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// Модели шаблонов подписей. Соответствуют schemas Template* в openapi.yaml.

var variableKeyRe = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// Template — шаблон подписи. В MVP без версионности: задачи генерации
// ссылаются на актуальный шаблон (см. Generation.LastTemplateUpdatedAt).
type Template struct {
	ID                uuid.UUID            `json:"id" db:"id"`
	UserID            uuid.UUID            `json:"-" db:"user_id"`
	Name              string               `json:"name" db:"name"`
	Description       string               `json:"description" db:"description"`
	BlocksUsage       BlocksUsage          `json:"blocks_usage" db:"blocks_usage"`                           // выбранные пресеты с настройками
	GlobalVariables   GlobalVariableMap    `json:"global_variables" db:"global_variables"`                   // key -> глобальная переменная
	PersonalVariables PersonalVariableList `json:"personal_variables_schema" db:"personal_variables_schema"` // схема персональных переменных
	GlobalStyles      GlobalStyles         `json:"global_styles" db:"global_styles"`                         // глобальные стили шаблона
	CreatedAt         time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at" db:"updated_at"`
}

// Validate — структурная проверка шаблона (бизнес-правила — в сервисах).
func (t *Template) Validate() error {
	if t.ID == uuid.Nil {
		return fmt.Errorf("template.id is required")
	}
	if t.UserID == uuid.Nil {
		return fmt.Errorf("template.user_id is required")
	}
	if t.Name == "" {
		return fmt.Errorf("template.name is required")
	}
	seen := map[string]struct{}{}
	for _, v := range t.PersonalVariables {
		if !variableKeyRe.MatchString(v.Key) {
			return fmt.Errorf("personal variable %q: must match ^[a-z_][a-z0-9_]*$", v.Key)
		}
		if _, ok := seen[v.Key]; ok {
			return fmt.Errorf("personal variable %q is duplicated", v.Key)
		}
		seen[v.Key] = struct{}{}
	}
	return nil
}

// BlocksUsage — список использований пресетов в шаблоне (jsonb-колонка).
type BlocksUsage []BlockUsage

// Scan implements sql.Scanner.
func (b *BlocksUsage) Scan(src any) error {
	if src == nil {
		*b = BlocksUsage{}
		return nil
	}
	return JSONScan(src, b)
}

// Value implements driver.Valuer.
func (b BlocksUsage) Value() (driver.Value, error) {
	if b == nil {
		b = BlocksUsage{}
	}
	return JSONValue(b)
}

// BlockUsage — использование пресета внутри шаблона.
type BlockUsage struct {
	BlockID   uuid.UUID              `json:"block_id"`            // id пресета (uuid)
	Overrides map[string]interface{} `json:"overrides,omitempty"` // локальные переопределения стилей/настроек
	Condition *Condition             `json:"condition,omitempty"` // включение блока по условию
}

// GlobalVariableMap — глобальные переменные шаблона: key -> значение (jsonb).
type GlobalVariableMap map[string]GlobalVariable

// Scan implements sql.Scanner.
func (g *GlobalVariableMap) Scan(src any) error {
	if src == nil {
		*g = GlobalVariableMap{}
		return nil
	}
	return JSONScan(src, g)
}

// Value implements driver.Valuer.
func (g GlobalVariableMap) Value() (driver.Value, error) {
	if g == nil {
		g = GlobalVariableMap{}
	}
	return JSONValue(map[string]GlobalVariable(g))
}

// GlobalVariable — глобальная переменная шаблона.
type GlobalVariable struct {
	Type  string `json:"type"`            // константы VariableType*
	Value string `json:"value"`           // значение
	Label string `json:"label,omitempty"` //
}

// PersonalVariableList — схема персональных переменных шаблона (jsonb).
type PersonalVariableList []PersonalVariableDef

// Scan implements sql.Scanner.
func (p *PersonalVariableList) Scan(src any) error {
	if src == nil {
		*p = PersonalVariableList{}
		return nil
	}
	return JSONScan(src, p)
}

// Value implements driver.Valuer.
func (p PersonalVariableList) Value() (driver.Value, error) {
	if p == nil {
		p = PersonalVariableList{}
	}
	return JSONValue(p)
}

// PersonalVariableDef — определение персональной переменной (схема для редактора и маппинга CSV).
type PersonalVariableDef struct {
	Key         string       `json:"key"`                   // имя переменной
	Type        string       `json:"type"`                  // константы VariableType*
	Label       string       `json:"label,omitempty"`       //
	Required    bool         `json:"required,omitempty"`    //
	Default     string       `json:"default,omitempty"`     //
	Fallback    FallbackMode `json:"fallback,omitempty"`    // hide | empty | placeholder
	Placeholder string       `json:"placeholder,omitempty"` // значение заглушки (если fallback=placeholder)
}

// FallbackMode — константы поведения при пустой переменной.
type FallbackMode string

// GlobalStyles — глобальные стили шаблона (schemas.TemplateCreate.global_styles).
// Типизированы, чтобы защитить от опечаток в ключах (fontFamily vs font_family).
type GlobalStyles struct {
	FontFamily string `json:"fontFamily,omitempty"`
	FontSize   int    `json:"fontSize,omitempty"`
	BaseColor  string `json:"baseColor,omitempty"`
	TextColor  string `json:"textColor,omitempty"`
	LinkColor  string `json:"linkColor,omitempty"`
	BgColor    string `json:"bgColor,omitempty"`
}

// Scan implements sql.Scanner.
func (g *GlobalStyles) Scan(src any) error {
	if src == nil {
		*g = GlobalStyles{}
		return nil
	}
	return JSONScan(src, g)
}

// Value implements driver.Valuer.
func (g GlobalStyles) Value() (driver.Value, error) {
	return JSONValue(g)
}

// TemplateSummary — краткое представление шаблона для списка.
type TemplateSummary struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	BlocksCount int       `json:"blocks_count" db:"blocks_count"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
