package builder

import (
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// Привязки {{ключ}} в конфигах кирпичиков разрешаются из Values,
// переданных на предпросмотр (Preview), без структурного контекста.
func TestPreviewWithValues(t *testing.T) {
	svc := mustService(t)
	blocks := []models.TemplateBlock{
		{InstanceID: "1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "{{fullName}}"}},
		{InstanceID: "2", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{position}}"}},
		{InstanceID: "3", Brick: "kvRow", Enabled: true, Config: map[string]any{
			"label": "E-Mail:", "value": "{{email}}", "href": "mailto:{{email}}",
		}},
	}

	out, err := svc.Preview(models.DefaultTheme(), blocks, map[string]any{
		"fullName": "Пётр Петров",
		"position": "Инженер",
		"email":    "petrov@sealur.ru",
	})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	for _, want := range []string{"Пётр Петров", "Инженер", "petrov@sealur.ru", "mailto:petrov@sealur.ru"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview does not contain %q\n%s", want, out)
		}
	}
}

// Пустое значение поля скрывает строку целиком.
func TestMissingValueHidesRow(t *testing.T) {
	svc := mustService(t)
	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{
		{InstanceID: "1", Brick: "kvRow", Enabled: true, Config: map[string]any{"label": "E-Mail:", "value": "{{email}}"}},
	}, map[string]any{})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if strings.Contains(out, "E-Mail:") {
		t.Errorf("row with missing value should be hidden\n%s", out)
	}
}

// Несколько переменных в одной строке: все плейсхолдеры подставляются,
// пустая переменная уносит с собой соседний разделитель, а строка из одних
// пустых переменных становится пустой и скрывается рендером строки.
func TestResolveValueMultipleVariables(t *testing.T) {
	cases := []struct {
		name   string
		in     string
		values map[string]any
		want   string
	}{
		{"обе заполнены", "{{position}} · {{companyName}}", map[string]any{"position": "Менеджер", "companyName": "ООО «Силур»"}, "Менеджер · ООО «Силур»"},
		{"пустая первая", "{{position}} · {{companyName}}", map[string]any{"companyName": "ООО «Силур»"}, "ООО «Силур»"},
		{"пустая вторая", "{{position}} · {{companyName}}", map[string]any{"position": "Менеджер"}, "Менеджер"},
		{"обе пустые", "{{position}} · {{companyName}}", map[string]any{}, ""},
		{"пустая середина", "{{a}} · {{b}} · {{c}}", map[string]any{"a": "1", "c": "3"}, "1 · 3"},
		{"сырой текст без переменных не трогаем", "С уважением,", map[string]any{}, "С уважением,"},
		{"префикс ссылки", "mailto:{{email}}", map[string]any{"email": "a@b.ru"}, "mailto:a@b.ru"},
		{"многострочный текст сохраняет переносы", "{{a}}\n{{b}}", map[string]any{"a": "1"}, "1\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveValue(tc.in, models.RenderContext{Values: tc.values})
			if got != tc.want {
				t.Errorf("resolveValue(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TemplateFields собирает ключи из плейсхолдеров, включая
// вложенные колонки и развёрнутый пресет identityCard.
func TestTemplateFields(t *testing.T) {
	blocks := []models.TemplateBlock{
		{
			InstanceID: "c", Brick: "twoColumns", Enabled: true,
			Columns: [][]models.TemplateBlock{
				{{InstanceID: "1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "{{fullName}}"}}},
				{{InstanceID: "2", Brick: "kvRow", Enabled: true, Config: map[string]any{
					// mobile, а не phone: полного поля phone в предзаполненных больше
					// нет — телефон карточки собирается сегментами main/ext.
					"label": "Моб.тел.:", "value": "{{mobile}}", "href": "tel:{{mobile}}",
				}}},
			},
		},
	}

	fields := TemplateFields(blocks)
	var keys []string
	byKey := map[string]FieldSpec{}
	for _, f := range fields {
		keys = append(keys, f.Key)
		byKey[f.Key] = f
	}
	if strings.Join(keys, ",") != "fullName,mobile" {
		t.Fatalf("keys = %v, want [fullName mobile]", keys)
	}
	if byKey["fullName"].Group != "template" {
		t.Errorf("fullName group = %q, want template", byKey["fullName"].Group)
	}
	if byKey["mobile"].Group != "employee" || byKey["mobile"].Type != FieldPhone {
		t.Errorf("mobile spec = %+v, want predefined employee/phone", byKey["mobile"])
	}

	// Пресет identityCard: поля подмешиваются из развёрнутого дерева по
	// плейсхолдерам, оставленным в группе base.
	presetBlocks := []models.TemplateBlock{{
		InstanceID: "id1", Brick: "identityCard", Enabled: true,
		Config: map[string]any{"base": map[string]any{
			"name":     "{{name}}",
			"position": "{{position}}",
		}},
	}}
	presetFields := TemplateFields(presetBlocks)
	presetKeys := map[string]bool{}
	for _, f := range presetFields {
		presetKeys[f.Key] = true
	}
	for _, want := range []string{"name", "position"} {
		if !presetKeys[want] {
			t.Errorf("preset fields missing %q (got %v)", want, presetFields)
		}
	}
}

// Общие значения шаблона (company-*) подмешиваются под значения строки:
// отсутствующее/пустое в строке берётся из общих, непустое побеждает,
// исходные карты не мутируются.
func TestMergeValues(t *testing.T) {
	defaults := map[string]any{
		"companyName":    "ООО «Силур»",
		"companyWebsite": "https://sealur.ru",
		"ext":            "",
	}
	row := map[string]any{
		"name":           "Иван Иванов",
		"companyName":    "", // пустое в строке — не перекрытие, берём общее
		"companyWebsite": "https://other.example",
		"mobile":         nil,
	}

	got := MergeValues(defaults, row)
	want := map[string]any{
		"companyName":    "ООО «Силур»",
		"companyWebsite": "https://other.example",
		"name":           "Иван Иванов",
	}
	if len(got) != len(want) {
		t.Fatalf("merged = %+v, want %+v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("merged[%q] = %v, want %v (all: %+v)", k, got[k], v, got)
		}
	}
	if row["companyName"] != "" || len(defaults) != 3 {
		t.Errorf("MergeValues mutated inputs: row=%+v defaults=%+v", row, defaults)
	}
	if got := MergeValues(nil, nil); got == nil || len(got) != 0 {
		t.Errorf("MergeValues(nil, nil) = %+v, want empty non-nil map", got)
	}
	// Число 0 — непустое значение, перекрывает общее.
	got = MergeValues(map[string]any{"ext": "111"}, map[string]any{"ext": 0})
	if got["ext"] != 0 {
		t.Errorf("zero value should override default, got %+v", got)
	}
}

// TemplateFieldsWithDefaults проставляет Default из общих значений шаблона
// только полям, привязанным в блоках.
func TestTemplateFieldsWithDefaults(t *testing.T) {
	blocks := []models.TemplateBlock{
		{InstanceID: "1", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{companyName}} {{name}}"}},
	}
	fields := TemplateFieldsWithDefaults(blocks, map[string]any{
		"companyName": "ООО «Силур»",
		"unused":      "значение не из блоков",
	})
	byKey := map[string]FieldSpec{}
	for _, f := range fields {
		byKey[f.Key] = f
	}
	if got := byKey["companyName"].Default; got != "ООО «Силур»" {
		t.Errorf("companyName default = %q, want ООО «Силур»", got)
	}
	if got := byKey["name"].Default; got != "" {
		t.Errorf("name default = %q, want empty (общего значения нет)", got)
	}
	if _, ok := byKey["unused"]; ok {
		t.Errorf("unused default leaked into fields: %+v", fields)
	}
}

// SampleValuesFor: демо-значения полей из блоков — Sample предзаполненного
// поля, у bool настоящий bool true (не строка), у company без Sample —
// каталожный Default, у пользовательской переменной — её Label/ключ.
func TestSampleValuesFor(t *testing.T) {
	blocks := []models.TemplateBlock{
		{InstanceID: "1", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{name}} {{companyName}} {{department}}"}},
		{InstanceID: "2", Brick: "kvRow", Enabled: true, Config: map[string]any{
			"label": "Моб.тел.:", "value": "{{mobile}}", "hasTelegram": "{{hasTelegram}}",
		}},
	}
	got := SampleValuesFor(blocks)
	if got["name"] != "Иван Иванов" {
		t.Errorf("name sample = %v, want Иван Иванов", got["name"])
	}
	if got["hasTelegram"] != true {
		t.Errorf("hasTelegram sample = %v (%T), want bool true", got["hasTelegram"], got["hasTelegram"])
	}
	if got["companyName"] != "ООО «Силур»" {
		t.Errorf("companyName sample = %v, want каталожный Default", got["companyName"])
	}
	if got["department"] != "department" {
		t.Errorf("custom field sample = %v, want label fallback department", got["department"])
	}
	if _, ok := got["position"]; ok {
		t.Errorf("unused field leaked into samples: %+v", got)
	}
}

// Пикер редактора: предзаполненные поля + пользовательские из шаблона.
func TestAvailableFieldSpecs(t *testing.T) {
	blocks := []models.TemplateBlock{
		{InstanceID: "1", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{department}} {{email}}"}},
	}
	specs := AvailableFieldSpecs(blocks)

	var keys []string
	for _, s := range specs {
		keys = append(keys, s.Key)
	}
	joined := strings.Join(keys, ",")
	// Предзаполненные начинаются с name/position/local: полных email/phone
	// в списке нет (сегменты), поэтому email здесь — пользовательское поле
	// шаблона, добавляемое в хвост по порядку появления.
	if !strings.HasPrefix(joined, "name,position,local,") {
		t.Errorf("picker should start with predefined fields, got %v", keys)
	}
	if !strings.HasSuffix(joined, ",email") {
		t.Errorf("picker should end with custom template fields, got %v", keys)
	}
	if strings.Count(joined, "email") != 1 {
		t.Errorf("email duplicated in picker: %v", keys)
	}
	if strings.Contains(joined, "phone") {
		t.Errorf("full phone field must not be predefined (segmented in card), got %v", keys)
	}
}
