package models

// Константы типов и статусов, используемые моделями и сервисами.
// Имена значений соответствуют OpenAPI-контракту (openapi.yaml).

// LayoutType — способ компоновки атомов внутри блока.
const (
	LayoutVertical   = "vertical"   // атомы друг под другом
	LayoutHorizontal = "horizontal" // атомы в одну строку
	LayoutColumns    = "columns"    // атомы по колонкам (ячейкам)
)

// AtomType — семантические типы атомов подписи.
const (
	AtomTypePhoto      = "photo"      // фотография сотрудника
	AtomTypeImage      = "image"      // произвольное изображение (URL или data:image)
	AtomTypeName       = "name"       // ФИО
	AtomTypePosition   = "position"   // должность
	AtomTypeDepartment = "department" // отдел/подразделение
	AtomTypeText       = "text"       // произвольный текст
	AtomTypeContact    = "contact"    // контакт (email/phone/website) с меткой
	AtomTypeSocial     = "social"     // иконка соцсети со ссылкой
	AtomTypeMessengers = "messengers" // строка мессенджеров с флагами показа
	AtomTypeDivider    = "divider"    // разделитель
	AtomTypeButton     = "button"     // кнопка-ссылка
	AtomTypeBanner     = "banner"     // промо-баннер
	AtomTypeLogo       = "logo"       // логотип компании
	AtomTypeDisclaimer = "disclaimer" // дисклеймер (конфиденциальность)
	AtomTypeLink       = "link"       // обычная ссылка
	AtomTypeIcon       = "icon"       // иконка (спрайт/emoji)
)

// VariableType — типы переменных (schemas.VariableType в OpenAPI).
const (
	VariableTypeText     = "text"
	VariableTypeEmail    = "email"
	VariableTypePhone    = "phone"
	VariableTypeURL      = "url"
	VariableTypeImageURL = "image_url"
	VariableTypeBoolean  = "boolean"
	VariableTypeHTML     = "html"
)

// VariableScope — область видимости переменной.
const (
	ScopeGlobal   = "global"
	ScopePersonal = "personal"
)

// FallbackMode — поведение при пустом значении переменной.
const (
	FallbackHide        = "hide"        // скрыть строку/атом
	FallbackEmpty       = "empty"       // оставить пустое место
	FallbackPlaceholder = "placeholder" // подставить заглушку (placeholder)
)

// ConditionOperator — операторы условия видимости (schemas.Condition.operator).
const (
	OpNotEmpty  = "not_empty"
	OpEmpty     = "empty"
	OpEquals    = "equals"
	OpNotEquals = "not_equals"
	OpTrue      = "true"
	OpFalse     = "false"
)

// GenerationStatus — статусы задачи генерации (schemas.GenerationStatus).
const (
	StatusDraft      = "draft"
	StatusGenerating = "generating"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

// ExportType — форматы экспорта (в MVP только html_zip).
const (
	ExportTypeHTMLZip = "html_zip"
)

// ExportStatus — статусы экспорта.
const (
	ExportPending    = "pending"
	ExportProcessing = "processing"
	ExportCompleted  = "completed"
	ExportFailed     = "failed"
)

// RenderWarningType — типы предупреждений при рендере (schemas.RenderWarning.type).
const (
	WarningEmpty         = "empty"          // переменная пустая
	WarningInvalidFormat = "invalid_format" // невалидный формат (email, phone, url)
	WarningFallbackUsed  = "fallback_used"  // использован fallback
)

// ValidationErrorType — типы ошибок валидации строк (schemas.ValidationReport.errors.error).
const (
	ErrorInvalidEmail  = "invalid_email"
	ErrorInvalidPhone  = "invalid_phone"
	ErrorInvalidURL    = "invalid_url"
	ErrorEmptyRequired = "empty_required"
)

// Лимиты MVP (см. openapi.yaml info.limits).
const (
	LimitCSVSizeBytes = 10 * 1024 * 1024 // ≤ 10 МБ
	LimitCSVRows      = 10000            // ≤ 10 000 строк
	LimitRawHTMLSize  = 100 * 1024       // ≤ 100 КБ
	ExportTTL         = 7 * 24           // часов — 7 дней
	DefaultPerPage    = 50
	MaxPerPage        = 100
)
