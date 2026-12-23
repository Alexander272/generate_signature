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
	ParamGroup    ParamType = "group"     // один вложенный объект связанных полей (не список)
	ParamBool     ParamType = "bool"      // переключатель вкл/выкл (фронт рендерит Switch)
)

// ParamSegmentSpec — один редактируемый кусок сегментного параметра
// (см. ParamSpec.Template): вводится отдельным полем в общей рамке,
// значение собирается шаблоном в одну строку конфига.
type ParamSegmentSpec struct {
	Name          string `json:"name"` // ключ сегмента в шаблоне: {name}
	Label         string `json:"label,omitempty"`
	AllowFieldRef bool   `json:"allowFieldRef,omitempty"` // AllowFieldRef разрешает пользователю выбрать поле данных вместо фиксированной строки
	Default       string `json:"default,omitempty"`       // предзаполненное значение сегмента (можно менять)
	Placeholder   string `json:"placeholder,omitempty"`
	Mask          string `json:"mask,omitempty"` // IMask-паттерн сегмента, напр. +7 (000) 000-00-00
	Flex          int    `json:"flex,omitempty"` // относительная ширина сегмента в рамке (по умолчанию 1)
}

type ParamSpec struct {
	Name        string    `json:"name"`
	Label       string    `json:"label"`
	Type        ParamType `json:"type"`
	Required    bool      `json:"required"`
	Default     any       `json:"default,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Help        string    `json:"help,omitempty"`
	// Mask — IMask-паттерн значения параметра целиком (0 — цифра):
	// пользователю не нужно форматировать телефон вручную.
	Mask string `json:"mask,omitempty"`
	// Multiline — фронт рендерит значение textarea: переносы строк значимы
	// (дисклеймер: каждая строка — отдельный абзац на рендере).
	Multiline bool `json:"multiline,omitempty"`
	// Template собирает значение из сегментов: "{local}@{domain}",
	// необязательные части — в квадратных скобках: "{main}[ (доб. {ext})]"
	// (группа выпадает из сборки, если все её сегменты пустые).
	// Используется вместе с Segments; сегменты без дефолта остаются пустыми,
	// предзаполненные (Default) можно править. Рендерится сегментными полями
	// в одной рамке (литералы шаблона между ними — как «единицы» в макете).
	Template string             `json:"template,omitempty"`
	Segments []ParamSegmentSpec `json:"segments,omitempty"`
	// AllowFieldRef разрешает пользователю выбрать поле данных вместо фиксированной строки
	AllowFieldRef bool `json:"allowFieldRef,omitempty"`
	// ItemFields описывает элемент списка для ParamItems: по ним фронт
	// строит редактор пунктов/кнопок (текст, ссылка, номер…).
	// Значение параметра — массив объектов: [{...}, {...}].
	ItemFields []ParamSpec `json:"itemFields,omitempty"`
	// Fields описывает вложенные поля для ParamGroup. Значение параметра —
	// один объект: {"src": "...", "href": "..."}, а не массив (в отличие от
	// ItemFields у ParamItems), поэтому это отдельное поле, а не переиспользование.
	Fields []ParamSpec `json:"fields,omitempty"`
}

type BrickSpec struct {
	Name        string     `json:"name"`
	Title       string     `json:"title"`       // понятное название в UI
	Description string     `json:"description"` // что делает
	Category    string     `json:"category"`    // layout | text | contacts | media | blocks
	Kind        BrickKind  `json:"kind"`
	Level       BrickLevel `json:"level"` // simple | advanced — доступность в режимах редактора
	// ThemeFields — ключи BlockTheme (json-имена: accentColor, textColor,
	// fontStack, spacingPx, …), которые рендер этого кирпича реально читает
	// и которые заметно влияют на результат. Редактор темы показывает
	// только их: поля, не влияющие на блок (напр. cellBg у kvRow), скрыты.
	// Пусто — тема для блока бессмысленна (bannerRow: одна картинка).
	ThemeFields []string    `json:"themeFields,omitempty"`
	Params      []ParamSpec `json:"params"`
}

// Справочник полей данных для редактора — PredefinedFields и TemplateFields
// в fieldref.go.
