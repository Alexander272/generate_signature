package builder

// Типы каталога кирпичиков: метаданные, по которым фронт строит палитру и формы.
// Сама спецификация кирпичика живёт рядом с его рендером (см. *Def() в файлах
// кирпичиков) и регистрируется одним вызовом в service.go — отдельного
// реестра-дубля не существует.

// BrickKind определяет, куда редактор может вставлять кирпичик.
type BrickKind string

const (
	KindRow             BrickKind = "row"              // строка внутри блока/колонки
	KindStandaloneBlock BrickKind = "standalone_block" // самостоятельный блок верхнего уровня
)

// BrickLevel — режим редактора, в котором кирпичик доступен пользователю.
//
// Отличие режимов — только в палитре UI, движок рендера один и тот же:
//   - LevelSimple ("Простой"): готовые блоки целиком (карточка сотрудника,
//     нумерованный список, сетка кнопок). Пользователь выбирает блок и
//     заполняет его форму.
//   - LevelAdvanced ("Конструктор"): мелкие кирпичики (строки, логотип и т.д.),
//     из которых продвинутый пользователь собирает подпись сам.
type BrickLevel string

const (
	LevelSimple   BrickLevel = "simple"
	LevelAdvanced BrickLevel = "advanced"
)

// ParamType задаёт тип поля ввода в форме редактора на фронте.
type ParamType string

const (
	ParamString   ParamType = "string"
	ParamInt      ParamType = "int"
	ParamColor    ParamType = "color"     // используется редактором темы (BlockTheme), не параметрами кирпичиков
	ParamFieldRef ParamType = "field_ref" // привязка к полю сотрудника/компании/блока
	ParamItems    ParamType = "items"     // список элементов (для карточек/сеток)
)

type ParamSpec struct {
	Name        string    `json:"name"`
	Label       string    `json:"label"`
	Type        ParamType `json:"type"`
	Required    bool      `json:"required"`
	Default     any       `json:"default,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Help        string    `json:"help,omitempty"`
	// AllowFieldRef разрешает пользователю выбрать поле данных вместо фиксированной строки
	AllowFieldRef bool `json:"allowFieldRef,omitempty"`
	// ItemFields описывает элемент списка для ParamItems: по ним фронт
	// строит редактор пунктов/кнопок (текст, ссылка, номер…).
	ItemFields []ParamSpec `json:"itemFields,omitempty"`
}

type BrickSpec struct {
	Name        string      `json:"name"`
	Title       string      `json:"title"`       // понятное название в UI
	Description string      `json:"description"` // что делает
	Category    string      `json:"category"`    // layout | text | contacts | media | blocks
	Kind        BrickKind   `json:"kind"`
	Level       BrickLevel  `json:"level"` // simple | advanced — доступность в режимах редактора
	Params      []ParamSpec `json:"params"`
}

// Справочник полей данных для редактора — PredefinedFields и TemplateFields
// в fieldref.go.
