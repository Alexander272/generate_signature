package models

// Модели данных для рендера.
// Отдельной структуры компании больше нет: её поля (companyName,
// companyWebsite, companyLogoUrl) — обычные ключи Values. Но значения,
// одинаковые для всех сотрудников шаблона, заполняются один раз в
// Template.DefaultValues и подмешиваются под строку на рендере
// (builder.MergeValues); в каждой строке/CSV их повторять не нужно.

// NumberedItem — пункт нумерованного списка. Номер не хранится: рендер
// проставляет его по порядку видимых пунктов (01, 02, …).
type NumberedItem struct {
	Text string `json:"text"`
	Href string `json:"href"`
}

type GridButtonItem struct {
	Text string `json:"text"`
	Href string `json:"href"`
}

type RenderContext struct {
	Theme Theme
	// Values — заполненные пользователем данные строки/профиля по ключам
	// полей (см. builder.PredefinedFields и builder.TemplateFields):
	// {"email": "...", "fullName": "..."}. Привязки в конфигах
	// ("{{email}}") разрешаются из них.
	Values map[string]any
}

type TemplateBlock struct {
	InstanceID string         `json:"instanceId"`
	Brick      string         `json:"brick"`
	Enabled    bool           `json:"enabled"`
	Theme      BlockTheme     `json:"theme,omitempty"`
	Config     map[string]any `json:"config,omitempty"`
	// Columns — дочерние блоки контейнеров (например, twoColumns):
	// каждая вложенная последовательность — одна колонка.
	Columns [][]TemplateBlock `json:"columns,omitempty"`
}

// Компайлер декларативных шаблонов (список блоков из JSONB)
//
// Logo — группа полей логотипа (ParamGroup в identityCardDef): в конфиге
// блока лежит вложенным объектом {"logo":{...}}, а не плоскими ключами.
type LogoConfig struct {
	Src   string `json:"src"`
	Href  string `json:"href"`
	Alt   string `json:"alt"`
	Width int    `json:"width"`
}

// BaseConfig — группа «Основная информация» (ParamGroup в identityCardDef):
// вложенный объект {"base":{...}} с текстами строк карточки.
type BaseConfig struct {
	Name        string `json:"name"`
	Position    string `json:"position"`
	CompanyName string `json:"companyName"`
	Phone       string `json:"phone"`
	Mobile      string `json:"mobile"`
	// Иконки мессенджеров у мобильного номера (как флажки в оригинальной
	// программе): bool литерал — иконка в шаблоне для всех, строка
	// "{{hasTelegram}}" — по значению поля в данных строки (builder.resolveBool).
	HasTelegram    any    `json:"hasTelegram"`
	HasWhatsApp    any    `json:"hasWhatsApp"`
	Email          string `json:"email"`
	CompanyWebsite string `json:"companyWebsite"`
}

type SideCardConfig struct {
	Logo     LogoConfig `json:"logo"`
	Base     BaseConfig `json:"base"`
	Greeting string     `json:"greeting"`
}

type NumberedCardConfig struct {
	Title string         `json:"title"`
	Items []NumberedItem `json:"items"`
}

type ButtonGridConfig struct {
	Title string           `json:"title"`
	Items []GridButtonItem `json:"items"`
}

type TwoColumnsConfig struct {
	GapPx int `json:"gapPx"`
	// Divider — вертикальный разделитель между колонками. Указатель, чтобы
	// отсутствие поля (nil) означало true, а явный false — без разделителя.
	Divider *bool `json:"divider,omitempty"`
}
