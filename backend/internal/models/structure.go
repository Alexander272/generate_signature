package models

// ---- Двухуровневая модель: блоки (композиции) -> атомы ----

// Structure — корневой контейнер подписи. Хранится в templates.blocks как JSON.
type Structure struct {
	Blocks []Block `json:"blocks"`
}

// Block — готовая композиция (шаблон в шаблоне) с layout-ом и атомами по колонкам.
type Block struct {
	Id         string                 `json:"id"`
	Type       string                 `json:"type"` // семантический тип блока (header, contacts, о компании и т.п.)
	Layout     BlockLayout            `json:"layout"`
	Borders    []Border               `json:"borders,omitempty"` // границы всего блока
	Margin     Spacing                `json:"margin,omitempty"`
	Padding    Spacing                `json:"padding,omitempty"`
	Config     map[string]interface{} `json:"config,omitempty"` // ширина, фон и пр.
	Variables  map[string]interface{} `json:"variables,omitempty"` // значения переменных блока (дефолты/настройки)
	Cells      []Cell                 `json:"cells"`
	Conditions []Condition            `json:"conditions,omitempty"` // блок рендерится при выполнении всех условий
}

// Condition — логическое условие показа атома/блока по переменной из CSV.
type Condition struct {
	Var   string `json:"var"`             // имя переменной ({{mobile}}, {{showTelegram}})
	Op    string `json:"op"`              // not_empty | empty | equals | not_equals | true | false
	Value string `json:"value,omitempty"` // для equals/not_equals
}

// BlockLayout — способ компоновки атомов внутри блока.
type BlockLayout struct {
	Type    string `json:"type"`              // vertical | horizontal | columns
	Columns int    `json:"columns,omitempty"` // для columns (2 или 3)
	Gap     int    `json:"gap,omitempty"`     // отступ между колонками/строками (px)
}

// Spacing — точные отступы (требование: margin/padding текстовых блоков).
type Spacing struct {
	Top    int `json:"top,omitempty"`
	Right  int `json:"right,omitempty"`
	Bottom int `json:"bottom,omitempty"`
	Left   int `json:"left,omitempty"`
}

// Border — граница колонки/блока (требование: цвет и толщина границ конкретных колонок).
type Border struct {
	Side  string `json:"side"` // left | right
	Color string `json:"color,omitempty"`
	Width int    `json:"width,omitempty"`
}

// Cell — одна колонка внутри блока (для horizontal/columns) либо единственная зона (для vertical).
type Cell struct {
	Atoms   []Atom   `json:"atoms"`
	Borders []Border `json:"borders,omitempty"` // границы именно этой колонки
	Padding Spacing  `json:"padding,omitempty"`
	Width   int      `json:"width,omitempty"` // фиксированная ширина (px), иначе автораспределение
}

// Atom — маленький смысловой элемент подписи.
type Atom struct {
	Type       string                 `json:"type"`                 // photo | image | name | position | department | text | contact | social | messengers | divider | button | banner | logo | disclaimer
	Value      string                 `json:"value,omitempty"`      // текст/имя/должность/URL/номер (может содержать {{var}})
	Label      *ContactLabel          `json:"label,omitempty"`      // только contact
	Config     map[string]interface{} `json:"config,omitempty"`     // showTelegram/showWhatsApp и пр.
	Conditions []Condition            `json:"conditions,omitempty"` // атом рендерится при выполнении всех условий
}

// ContactLabel — настраиваемая текстовая метка контакта (требование: «Тел.:» жирным нужного цвета).
type ContactLabel struct {
	Text  string `json:"text,omitempty"`
	Bold  bool   `json:"bold,omitempty"`
	Color string `json:"color,omitempty"`
}

// CSVMapping — связь колонки CSV с переменной (маппинг на входе).
type CSVMapping struct {
	CSVColumn string `json:"csvColumn"`
	VarKey    string `json:"varKey"`
}
