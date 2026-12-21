package models

// Модели данных для рендера.
// Отдельной структуры компании больше нет: её поля (companyName,
// companyWebsite, companyLogoUrl) — обычные ключи Values, заполняемые
// пользователем/CSV наравне с остальными данными сотрудника.

type EmployeeData struct {
	Name     string `json:"name"`
	Position string `json:"position"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Mobile   string `json:"mobile"`
}

type NumberedItem struct {
	Num  string `json:"num"`
	Text string `json:"text"`
	Href string `json:"href"`
}

type GridButtonItem struct {
	Text string `json:"text"`
	Href string `json:"href"`
}

type BlockData struct {
	Title string         `json:"title"`
	Items []NumberedItem `json:"items"`
}

type RenderContext struct {
	Theme Theme
	E     EmployeeData
	Block BlockData
	// Values — заполненные пользователем данные строки/профиля по ключам
	// полей (см. builder.PredefinedFields и builder.TemplateFields):
	// {"email": "...", "fullName": "..."}. Привязки в конфигах кирпичиков
	// ("{{email}}") разрешаются из них; явные значения имеют приоритет над
	// полями E/Block, которые подмешиваются как предзаполнение.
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

// Компилятор декларативных шаблонов (список блоков из JSONB)
type SideCardConfig struct {
	LogoWidth int    `json:"logoWidth"`
	Greeting  string `json:"greeting"`
	Title     string `json:"title"`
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
