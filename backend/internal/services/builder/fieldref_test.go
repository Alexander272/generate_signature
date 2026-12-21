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

// Явные Values имеют приоритет над предзаполнением из структур E/Company —
// в том числе для легаси-привязок пресета identityCard (".E.Email").
func TestValuesOverrideSeededContext(t *testing.T) {
	svc := mustService(t)
	ctx := fullCtx() // E.Email = ivanov@sealur.ru
	ctx.Values = map[string]any{"email": "row@sealur.ru"}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{
		{InstanceID: "p", Brick: "identityCard", Enabled: true},
	}, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	if !strings.Contains(out, "row@sealur.ru") {
		t.Errorf("Values did not override seeded email\n%s", out)
	}
	if strings.Contains(out, "ivanov@sealur.ru") {
		t.Errorf("seeded email leaked despite Values override\n%s", out)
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

// TemplateFields собирает ключи из плейсхолдеров и легаси-expr, включая
// вложенные колонки и развёрнутый пресет identityCard.
func TestTemplateFields(t *testing.T) {
	blocks := []models.TemplateBlock{
		{
			InstanceID: "c", Brick: "twoColumns", Enabled: true,
			Columns: [][]models.TemplateBlock{
				{{InstanceID: "1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "{{fullName}}"}}},
				{{InstanceID: "2", Brick: "kvRow", Enabled: true, Config: map[string]any{
					"label": "Тел.:", "value": "{{phone}}", "href": "tel:{{phone}}",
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
	if strings.Join(keys, ",") != "fullName,phone" {
		t.Fatalf("keys = %v, want [fullName phone]", keys)
	}
	if byKey["fullName"].Group != "template" {
		t.Errorf("fullName group = %q, want template", byKey["fullName"].Group)
	}
	if byKey["phone"].Group != "employee" || byKey["phone"].Type != FieldPhone {
		t.Errorf("phone spec = %+v, want predefined employee/phone", byKey["phone"])
	}

	// Пресет identityCard: поля подмешиваются из его развёрнутого дерева.
	presetFields := TemplateFields([]models.TemplateBlock{{Brick: "identityCard", Enabled: true}})
	presetKeys := map[string]bool{}
	for _, f := range presetFields {
		presetKeys[f.Key] = true
	}
	for _, want := range []string{"companyLogoUrl", "companyWebsite", "companyName", "email"} {
		if !presetKeys[want] {
			t.Errorf("preset fields missing %q (got %v)", want, presetFields)
		}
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
	if !strings.HasPrefix(joined, "name,position,email,") {
		t.Errorf("picker should start with predefined fields, got %v", keys)
	}
	if !strings.HasSuffix(joined, ",department") {
		t.Errorf("picker should end with custom template field, got %v", keys)
	}
	if strings.Count(joined, "email") != 1 {
		t.Errorf("predefined email duplicated in picker: %v", keys)
	}
}
