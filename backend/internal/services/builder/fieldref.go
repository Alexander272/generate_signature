package builder

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// Слой данных шаблона.
// Привязка поля к кирпичику записывается в его конфиг плейсхолдером
// "{{ключ}}": целиком ("{{email}}") или внутри строки ("mailto:{{email}}").
// Пользователь выбирает поле из списка (PredefinedFields + пользовательские
// переменные шаблона), заполняет значения — они рендерятся через
// RenderContext.Values, предпросмотрятся (Preview) и после подтверждения
// сохраняются как models.SignatureData, чтобы не заполнять заново.

// FieldType — тип поля для построения формы заполнения в UI.
type FieldType string

const (
	FieldString FieldType = "string"
	FieldEmail  FieldType = "email"
	FieldPhone  FieldType = "phone"
	FieldURL    FieldType = "url"
	FieldBool   FieldType = "bool"
)

// FieldSpec — доступное для привязки поле данных.
type FieldSpec struct {
	Key   string `json:"key"`   // ключ в RenderContext.Values, напр. "email"
	Label string `json:"label"` // подпись в редакторе и форме заполнения (полная, чтобы было понятно)
	// EmailLabel — короткая подпись для самой подписи (email): «Тел.:» вместо
	// полного «Рабочий телефон». Не задана — используется Label.
	EmailLabel string `json:"emailLabel,omitempty"`
	// Default — значение по умолчанию: встроенный дефолт каталога (для
	// company-полей), в ответе полей конкретного шаблона перекрывается
	// общим значением шаблона (TemplateFieldsWithDefaults), чтобы форма
	// могла предзаполнить его или не спрашивать поле вовсе.
	Default string `json:"default,omitempty"`
	// Sample — демо-значение для превью черновика в конструкторе
	// (POST /preview, см. SampleValuesFor): у bool-полей это настоящий
	// bool true, а не строка "true", чтобы resolveBool не зависел от
	// того, откуда пришла строка данных. В реальный рендер/generation
	// (/render, пачки) Sample НЕ подмешивается — там только значения строки.
	Sample any       `json:"sample,omitempty"`
	Group  string    `json:"group"` // employee | company | block | template
	Type   FieldType `json:"type"`
}

// PredefinedFields — встроенные поля для привязки; значения берутся из
// Values, а для общих полей (группа company) — из DefaultValues шаблона,
// если в строке значение пустое или отсутствует (см. MergeValues).
var PredefinedFields = []FieldSpec{
	{Key: "name", Label: "ФИО сотрудника", EmailLabel: "ФИО:", Group: "employee", Type: FieldString, Sample: "Иван Иванов"},
	{Key: "position", Label: "Должность", EmailLabel: "Должность:", Group: "employee", Type: FieldString, Sample: "Ваша должность"},
	// Email и телефон целиком не предзаполняем: в карточке это сегменты
	// {local}@{domain} и {main} (доб. {ext}) со своими дефолтами в ParamSpec,
	// на строку остаются только local/ext. Полные {{email}}/{{phone}} при
	// необходимости подхватятся как пользовательские поля шаблона.
	// {Key: "email", Label: "Email сотрудника", EmailLabel: "E-Mail:", Group: "employee", Type: FieldEmail},
	{Key: "local", Label: "Имя ящика", Group: "employee", Type: FieldString, Sample: "test"},
	// {Key: "phone", Label: "Рабочий телефон", EmailLabel: "Тел.:", Group: "employee", Type: FieldPhone},
	{Key: "mobile", Label: "Мобильный телефон", EmailLabel: "Моб.тел.:", Group: "employee", Type: FieldPhone, Sample: "+7 (999) 999-99-99"},
	{Key: "ext", Label: "Добавочный номер", Group: "employee", Type: FieldPhone, Sample: "111"},
	// Флаги мессенджеров на строку (бывшие чекбоксы оригинала): у кого-то
	// есть Telegram/WhatsApp, у кого-то нет — решает значение в данных.
	// В превью конструктора Sample=true показывает обе иконки; в реальном
	// рендере флага нет (или он false) — иконки нет.
	{Key: "hasTelegram", Label: "Telegram", Group: "employee", Type: FieldBool, Sample: true},
	{Key: "hasWhatsApp", Label: "WhatsApp", Group: "employee", Type: FieldBool, Sample: true},
	{Key: "companyName", Label: "Название компании", EmailLabel: "Компания:", Group: "company", Type: FieldString, Default: "ООО «Силур»"},
	{Key: "companyWebsite", Label: "Сайт компании", EmailLabel: "Сайт:", Group: "company", Type: FieldURL, Default: "https://www.sealur.ru"},
	{Key: "companyLogoUrl", Label: "Логотип компании", EmailLabel: "Логотип:", Group: "company",
		Type: FieldURL, Default: "https://cloud.sealur.ru/index.php/s/jGrNdH68tcQqdHW/download"},
}

// emailLabelFor возвращает короткую подпись поля для подписи (email):
// EmailLabel, а если не задана — Label; неизвестный ключ — fallback.
func emailLabelFor(key, fallback string) string {
	for _, f := range PredefinedFields {
		if f.Key == key {
			if f.EmailLabel != "" {
				return f.EmailLabel
			}
			return f.Label
		}
	}
	return fallback
}

func predefinedField(key string) (FieldSpec, bool) {
	for _, f := range PredefinedFields {
		if f.Key == key {
			return f, true
		}
	}
	return FieldSpec{}, false
}

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.\-]+)\s*\}\}`)

// resolveValue разрешает привязки полей в параметре кирпичика:
// плейсхолдеры "{{ключ}}" — из Values. Отсутствующее или пустое значение
// даёт пустую строку, поэтому строки с пустыми данными скрываются
// (см. kvRow/textRow).
func resolveValue(s string, ctx models.RenderContext) string {
	if s == "" {
		return s
	}
	hadEmpty := false
	s = placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		value := stringifyValue(ctx.Values[key])
		if value == "" {
			hadEmpty = true
		}
		return value
	})
	// Несколько переменных в одной строке ("{{position}} · {{companyName}}"):
	// пустая переменная не должна оставлять висячий разделитель ("· Компания",
	// "Должность ·", а при всех пустых — строку из одного разделителя,
	// которая иначе не скрывается как пустая).
	if hadEmpty {
		s = cleanDanglingSeparators(s)
	}
	return s
}

// resolveBool разрешает bool-параметр в конкретную строку данных: значение
// может быть литералом (true/false из конфига шаблона — одинаково для всех)
// или плейсхолдером "{{hasTelegram}}" — тогда truthy определяется по
// значению поля в Values этой строки. Принимаются true/1/yes/да (строки из
// CSV и грида), числа != 0; отсутствующее/пустое — false.
func resolveBool(v any, ctx models.RenderContext) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		switch strings.ToLower(strings.TrimSpace(resolveValue(t, ctx))) {
		case "true", "1", "yes", "y", "да":
			return true
		}
		return false
	case float64:
		return t != 0
	case int:
		return t != 0
	case int64:
		return t != 0
	default:
		return false
	}
}

// separatorTokens — токены-разделители между переменными в одной строке.
var separatorTokens = map[string]bool{
	"·": true, "•": true, "|": true, "/": true,
	"—": true, "–": true, "-": true, ":": true, ";": true, ",": true,
}

// cleanDanglingSeparators убирает разделители-токены по краям строк и их
// дубли после подстановки пустых значений. Работает построчно, чтобы
// многострочный текст (дисклеймер) не терял переносы; вызывается только
// когда хоть одна переменная была пустой, поэтому обычный текст с
// пробелами и разделителями проходит без изменений.
func cleanDanglingSeparators(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		parts := strings.Fields(line)
		out := parts[:0]
		for _, part := range parts {
			if separatorTokens[part] && (len(out) == 0 || separatorTokens[out[len(out)-1]]) {
				continue
			}
			out = append(out, part)
		}
		for len(out) > 0 && separatorTokens[out[len(out)-1]] {
			out = out[:len(out)-1]
		}
		lines[i] = strings.Join(out, " ")
	}
	return strings.Join(lines, "\n")
}

func stringifyValue(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

// MergeValues накладывает значения строки поверх общих значений шаблона
// (Template.DefaultValues) и возвращает новую карту для рендера; исходные
// карты не трогает. Общие значения — то, что одинаково для всех строк
// шаблона (companyName, companyWebsite, companyLogoUrl): заполняются один
// раз на шаблоне, а не в каждой строке/CSV. Непустое значение строки
// побеждает; отсутствующее, nil или пустая (после обрезки пробелов)
// строка значит «взять общее» — так ведут себя и CSV-строки без колонки,
// и формы, отправляющие пустую строку. Следствие: намеренно «очистить»
// общее значение в одной строке нельзя — для этого правят сам шаблон.
// Всегда возвращает не-nil карту.
func MergeValues(defaults, values map[string]any) map[string]any {
	out := make(map[string]any, len(defaults)+len(values))
	for k, v := range defaults {
		if strings.TrimSpace(stringifyValue(v)) != "" {
			out[k] = v
		}
	}
	for k, v := range values {
		if strings.TrimSpace(stringifyValue(v)) != "" {
			out[k] = v
		}
	}
	return out
}

// TemplateFields возвращает все поля данных, привязанные в шаблоне
// (включая дочерние блоки колонок и развёрнутые пресеты identityCard),
// в порядке первого появления. По этому списку UI строит форму заполнения
// и маппинг колонок CSV. Предзаполненные поля возвращаются со своей спекой,
// пользовательские переменные — с Group "template" и Label = ключ.
func TemplateFields(blocks []models.TemplateBlock) []FieldSpec {
	seen := map[string]bool{}
	var out []FieldSpec

	add := func(key string) {
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		if spec, ok := predefinedField(key); ok {
			out = append(out, spec)
		} else {
			out = append(out, FieldSpec{Key: key, Label: key, Group: "template", Type: FieldString})
		}
	}

	var walkValue func(v any)
	walkValue = func(v any) {
		switch t := v.(type) {
		case string:
			for _, m := range placeholderRe.FindAllStringSubmatch(t, -1) {
				add(m[1])
			}
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				walkValue(t[k])
			}
		case []any:
			for _, item := range t {
				walkValue(item)
			}
		}
	}

	var walkBlock func(b models.TemplateBlock)
	walkBlock = func(b models.TemplateBlock) {
		// Пресет identityCard сам по себе привязок не хранит — они внутри
		// его дерева, поэтому сканируем развёрнутый вариант.
		if b.Brick == "identityCard" {
			if tree, err := expandIdentityCard(b); err == nil {
				walkBlock(tree)
				return
			}
		}
		walkValue(b.Config)
		for _, col := range b.Columns {
			for _, child := range col {
				walkBlock(child)
			}
		}
	}

	for _, b := range blocks {
		walkBlock(b)
	}
	return out
}

// TemplateFieldsWithDefaults — как TemplateFields, но каждой спецификации
// проставлен Default из общих значений шаблона (пустая строка, если общего
// значения нет). Так форма заполнения может предзаполнить общие поля или
// скрыть их, а не спрашивать одно и то же в каждой строке.
func TemplateFieldsWithDefaults(blocks []models.TemplateBlock, defaults map[string]any) []FieldSpec {
	fields := TemplateFields(blocks)
	for i := range fields {
		if v, ok := defaults[fields[i].Key]; ok {
			fields[i].Default = stringifyValue(v)
		}
	}
	return fields
}

// SampleValuesFor возвращает демо-значения для полей, привязанных в блоках:
// Sample поля (предзаполненные), иначе его каталожный Default (company-поля),
// иначе Label (пользовательская переменная показывается своим ключом, чтобы
// строка не пряталась в превью). Используется только черновым предпросмотром
// конструктора (POST /preview) — единственный источник правды о демо-данных,
// фронтовых SAMPLES больше нет. Приоритет слоёв там: явные Values >
// DefaultValues шаблона > эти демо-значения (см. MergeValues в хендлере).
func SampleValuesFor(blocks []models.TemplateBlock) map[string]any {
	fields := TemplateFields(blocks)
	out := make(map[string]any, len(fields))
	for _, f := range fields {
		switch {
		case f.Sample != nil:
			out[f.Key] = f.Sample
		case strings.TrimSpace(f.Default) != "":
			out[f.Key] = f.Default
		default:
			out[f.Key] = f.Label
		}
	}
	return out
}

// AvailableFieldSpecs — список полей для пикера привязки в редакторе:
// предзаполненные поля плюс пользовательские переменные, уже
// использованные в этом шаблоне.
func AvailableFieldSpecs(blocks []models.TemplateBlock) []FieldSpec {
	out := append([]FieldSpec(nil), PredefinedFields...)
	for _, f := range TemplateFields(blocks) {
		if _, ok := predefinedField(f.Key); !ok {
			out = append(out, f)
		}
	}
	return out
}
