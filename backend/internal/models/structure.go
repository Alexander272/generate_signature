package models

import (
	"database/sql/driver"
)

// Внутренняя модель структуры подписи: пресет → блок → ячейки/атомы → данные.
// Сериализуется в JSON и хранится в БД (structure пресета).
// API-контракт зафиксирован в openapi.yaml (schemas.Preset.structure).

// Structure — корневой контейнер подписи: упорядоченный список блоков.
type Structure struct {
	Blocks []Block `json:"blocks"`
}

// Block — готовый смысловой компонент (пресет) подписи. Хранится как jsonb.
type Block struct {
	ID           string                 `json:"id"`                      // идентификатор пресета (uuid)
	Type         string                 `json:"type"`                    // семантический тип (header, contacts, ...)
	Layout       Layout                 `json:"layout"`                  // способ компоновки атомов
	Borders      []Border               `json:"borders,omitempty"`       // границы блока
	Margin       Spacing                `json:"margin,omitempty"`        // внешние отступы
	Padding      Spacing                `json:"padding,omitempty"`       // внутренние отступы
	Config       map[string]interface{} `json:"config,omitempty"`        // ширина, фон и пр.
	Variables    map[string]interface{} `json:"variables,omitempty"`     // дефолтные значения переменных блока
	Atoms        []Atom                 `json:"atoms,omitempty"`         // атомы (vertical/horizontal)
	Cells        []Cell                 `json:"cells,omitempty"`         // колонки (columns)
	Conditions   []Condition            `json:"conditions,omitempty"`    // блок рендерится при выполнении всех условий
	HTMLArtifact string                 `json:"html_artifact,omitempty"` // готовая вёрстка блока (MJML, build-time)
}

// Scan implements sql.Scanner.
func (b *Block) Scan(src any) error {
	if src == nil {
		*b = Block{}
		return nil
	}
	return JSONScan(src, b)
}

// Value implements driver.Valuer.
func (b Block) Value() (driver.Value, error) {
	return JSONValue(b)
}

// Layout — схема компоновки атомов внутри блока.
type Layout struct {
	Type    string `json:"type"`              // vertical | horizontal | columns
	Columns int    `json:"columns,omitempty"` // для columns (2 или 3)
	Gap     int    `json:"gap,omitempty"`     // отступ между колонками/строками (px)
}

// Spacing — точные отступы.
type Spacing struct {
	Top    int `json:"top,omitempty"`
	Right  int `json:"right,omitempty"`
	Bottom int `json:"bottom,omitempty"`
	Left   int `json:"left,omitempty"`
}

// Border — граница блока/колонки.
type Border struct {
	Side  string `json:"side"`            // left | right | top | bottom
	Color string `json:"color,omitempty"` //
	Width int    `json:"width,omitempty"` //
}

// Cell — одна колонка (для columns) блока.
type Cell struct {
	Atoms   []Atom   `json:"atoms"`
	Borders []Border `json:"borders,omitempty"` // границы именно этой колонки
	Padding Spacing  `json:"padding,omitempty"`
	Width   int      `json:"width,omitempty"` // фиксированная ширина (px), иначе автораспределение
}

// Atom — минимальный смысловой элемент подписи.
type Atom struct {
	Type       string                 `json:"type"`                 // константы AtomType*
	Value      string                 `json:"value,omitempty"`      // текст/имя/должность/URL/номер (может содержать {{var}})
	Label      *ContactLabel          `json:"label,omitempty"`      // только для contact
	Config     map[string]interface{} `json:"config,omitempty"`     // showTelegram/showWhatsApp, размер и пр.
	Conditions []Condition            `json:"conditions,omitempty"` // атом рендерится при выполнении всех условий
}

// ContactLabel — настраиваемая текстовая метка контакта (например «Тел.:»).
type ContactLabel struct {
	Text  string `json:"text,omitempty"`
	Bold  bool   `json:"bold,omitempty"`
	Color string `json:"color,omitempty"`
}

// Condition — логическое условие показа атома/блока по переменной.
// Имена полей соответствуют schemas.Condition в OpenAPI. Хранится как jsonb.
type Condition struct {
	Variable string `json:"variable"`        // имя переменной ({{mobile}}, {{showTelegram}})
	Operator string `json:"operator"`        // константы Op*
	Value    string `json:"value,omitempty"` // ожидаемое значение (для equals/not_equals)
}

// Scan implements sql.Scanner.
func (c *Condition) Scan(src any) error {
	if src == nil {
		*c = Condition{}
		return nil
	}
	return JSONScan(src, c)
}

// Value implements driver.Valuer.
func (c Condition) Value() (driver.Value, error) {
	return JSONValue(c)
}
