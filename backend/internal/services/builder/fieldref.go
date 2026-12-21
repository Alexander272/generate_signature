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
)

// FieldSpec — доступное для привязки поле данных.
type FieldSpec struct {
	Key   string    `json:"key"`   // ключ в RenderContext.Values, напр. "email"
	Label string    `json:"label"` // подпись в редакторе и форме заполнения
	Group string    `json:"group"` // employee | company | block | template
	Type  FieldType `json:"type"`
}

// PredefinedFields — встроенные поля, значения которых предзаполняются из
// RenderContext (Company/E/Block), но могут быть перекрыты Values.
var PredefinedFields = []FieldSpec{
	{Key: "name", Label: "ФИО сотрудника", Group: "employee", Type: FieldString},
	{Key: "position", Label: "Должность", Group: "employee", Type: FieldString},
	{Key: "email", Label: "Email сотрудника", Group: "employee", Type: FieldEmail},
	{Key: "phone", Label: "Рабочий телефон", Group: "employee", Type: FieldPhone},
	{Key: "mobile", Label: "Мобильный телефон", Group: "employee", Type: FieldPhone},
	{Key: "companyName", Label: "Название компании", Group: "company", Type: FieldString},
	{Key: "companyWebsite", Label: "Сайт компании", Group: "company", Type: FieldURL},
	{Key: "companyLogoUrl", Label: "Логотип компании", Group: "company", Type: FieldURL},
	{Key: "blockTitle", Label: "Заголовок блока", Group: "block", Type: FieldString},
}

func predefinedField(key string) (FieldSpec, bool) {
	for _, f := range PredefinedFields {
		if f.Key == key {
			return f, true
		}
	}
	return FieldSpec{}, false
}

// legacyExprs — старые expr-ссылки на поля структурного контекста
// (их пишут пресеты: развёрнутое дерево identityCard). Отображаются на
// ключи Values, чтобы один резолвер обслуживал и новые плейсхолдеры,
// и легаси-привязки пресетов.
var legacyExprs = []struct{ expr, key string }{
	{".Company.LogoURL", "companyLogoUrl"},
	{".Company.Website", "companyWebsite"},
	{".Company.Name", "companyName"},
	{".Block.Title", "blockTitle"},
	{".E.Name", "name"},
	{".E.Position", "position"},
	{".E.Email", "email"},
	{".E.Phone", "phone"},
	{".E.Mobile", "mobile"},
}

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.\-]+)\s*\}\}`)

// seededContext возвращает копию ctx с Values, предзаполненными из
// структурных полей (Company/E/Block). Явные Values имеют приоритет:
// ключ, присутствующий в Values (даже с пустым значением), не перезаписывается.
func seededContext(ctx models.RenderContext) models.RenderContext {
	out := ctx
	vals := make(map[string]any, len(ctx.Values))
	for k, v := range ctx.Values {
		vals[k] = v
	}
	seed := map[string]string{
		"name":           ctx.E.Name,
		"position":       ctx.E.Position,
		"email":          ctx.E.Email,
		"phone":          ctx.E.Phone,
		"mobile":         ctx.E.Mobile,
		"companyName":    ctx.Company.Name,
		"companyWebsite": ctx.Company.Website,
		"companyLogoUrl": ctx.Company.LogoURL,
		"blockTitle":     ctx.Block.Title,
	}
	for k, v := range seed {
		if _, ok := vals[k]; !ok && v != "" {
			vals[k] = v
		}
	}
	out.Values = vals
	return out
}

// resolveValue разрешает привязки полей в параметре кирпичика:
// плейсхолдеры "{{ключ}}" — из Values, легаси-expr пресетов (".E.Email",
// "mailto:.E.Email") — из тех же Values по legacyExprs. Отсутствующее или
// пустое значение даёт пустую строку, поэтому строки с пустыми данными
// скрываются (см. kvRow/textRow).
func resolveValue(s string, ctx models.RenderContext) string {
	if s == "" {
		return s
	}
	s = placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		return stringifyValue(ctx.Values[key])
	})
	for _, l := range legacyExprs {
		if strings.Contains(s, l.expr) {
			s = strings.ReplaceAll(s, l.expr, stringifyValue(ctx.Values[l.key]))
		}
	}
	return s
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
			for _, l := range legacyExprs {
				if strings.Contains(t, l.expr) {
					add(l.key)
				}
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
