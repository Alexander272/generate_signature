package generation

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type fakeTemplates struct{ byID map[uuid.UUID]models.Template }

func (f *fakeTemplates) GetByID(_ context.Context, id uuid.UUID) (*models.Template, error) {
	tpl, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("template %s: %w", id, pgx.ErrNoRows)
	}
	return &tpl, nil
}

type fakeData struct {
	byID map[uuid.UUID]models.SignatureData
}

func (f *fakeData) GetByID(_ context.Context, id uuid.UUID) (*models.SignatureData, error) {
	d, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("signature data %s: %w", id, pgx.ErrNoRows)
	}
	return &d, nil
}

type fakeRegistry struct {
	byKey map[string]models.GeneratedSignature
}

func newFakeRegistry() *fakeRegistry {
	return &fakeRegistry{byKey: map[string]models.GeneratedSignature{}}
}

func (f *fakeRegistry) Upsert(_ context.Context, gen *models.GeneratedSignature) error {
	if existing, ok := f.byKey[gen.Key]; ok {
		gen.ID = existing.ID
	} else {
		gen.ID = uuid.New()
	}
	f.byKey[gen.Key] = *gen
	return nil
}
func (f *fakeRegistry) GetByKey(_ context.Context, key string) (*models.GeneratedSignature, error) {
	g, ok := f.byKey[key]
	if !ok {
		return nil, fmt.Errorf("generated %q: %w", key, pgx.ErrNoRows)
	}
	return &g, nil
}
func (f *fakeRegistry) List(_ context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error) {
	var out []models.GeneratedSignature
	for _, g := range f.byKey {
		if templateID == nil || g.TemplateID == *templateID {
			out = append(out, g)
		}
	}
	return out, nil
}
func (f *fakeRegistry) DeleteByKey(_ context.Context, key string) error {
	if _, ok := f.byKey[key]; !ok {
		return fmt.Errorf("generated %q: %w", key, pgx.ErrNoRows)
	}
	delete(f.byKey, key)
	return nil
}

func testTemplate(id uuid.UUID) models.Template {
	return models.Template{
		ID: id,
		Blocks: []models.TemplateBlock{
			{InstanceID: "1", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{position}}"}},
			{InstanceID: "2", Brick: "kvRow", Enabled: true, Config: map[string]any{"label": "E-Mail:", "value": "{{email}}", "href": "mailto:{{email}}"}},
		},
	}
}

func newTestService(t *testing.T) (*Service, *fakeTemplates, *fakeData, *fakeRegistry, *storage.Service) {
	t.Helper()
	bld, err := builder.NewBuilderService()
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.New(t.TempDir(), 0)
	if err != nil {
		t.Fatal(err)
	}
	templates := &fakeTemplates{byID: map[uuid.UUID]models.Template{}}
	data := &fakeData{byID: map[uuid.UUID]models.SignatureData{}}
	registry := newFakeRegistry()
	return New(templates, data, bld, store, registry), templates, data, registry, store
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Ivan.Petrov@Sealur.ru": "ivan-petrov-sealur-ru",
		"Иван Петров":           "ivan-petrov",
		"  --Hello__World-- ":   "hello_world",
		"О'Нил":                 "o-nil",
		"@@@":                   "",
		"":                      "",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenerateBatchKeysAndFailures(t *testing.T) {
	svc, templates, _, registry, store := newTestService(t)
	tplID := uuid.New()
	templates.byID[tplID] = testTemplate(tplID)

	rows := []Row{
		{Values: map[string]any{"email": "Ivan.Petrov@sealur.ru", "position": "Инженер"}},
		{Values: map[string]any{"email": "ivan.petrov@sealur.ru", "position": "Менеджер"}}, // дубль ключа
		{Values: map[string]any{"name": "Сидоров Сидор", "position": "Бухгалтер"}},         // ключа email нет — из name
		{Values: map[string]any{"position": "Без ключа"}},                                  // нечего положить в ключ
	}

	result, err := svc.GenerateBatch(context.Background(), tplID, rows, "email")
	if err != nil {
		t.Fatalf("GenerateBatch: %v", err)
	}
	wantKeys := []string{"ivan-petrov-sealur-ru", "ivan-petrov-sealur-ru-2", "sidorov-sidor"}
	if strings.Join(result.Generated, ",") != strings.Join(wantKeys, ",") {
		t.Errorf("generated = %v, want %v", result.Generated, wantKeys)
	}
	if len(result.Failed) != 1 || result.Failed[0].Index != 3 {
		t.Errorf("failed = %+v, want one failure at index 3", result.Failed)
	}

	// Файлы и реестр на месте, содержимое рендера корректно.
	html, err := store.Get("ivan-petrov-sealur-ru")
	if err != nil {
		t.Fatalf("Get generated: %v", err)
	}
	if !strings.Contains(html, "Инженер") || !strings.Contains(html, "Ivan.Petrov@sealur.ru") {
		t.Errorf("generated html unexpected:\n%s", html)
	}
	if len(registry.byKey) != 3 {
		t.Errorf("registry entries = %d, want 3", len(registry.byKey))
	}
}

// Общие значения шаблона подмешиваются под строку при генерации:
// пустое/отсутствующее в строке берётся из шаблона, заполненное — своё.
func TestGenerateAppliesTemplateDefaultValues(t *testing.T) {
	svc, templates, _, _, store := newTestService(t)
	ctx := context.Background()
	tplID := uuid.New()
	templates.byID[tplID] = models.Template{
		ID: tplID,
		Blocks: []models.TemplateBlock{
			{InstanceID: "1", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{companyName}} · {{position}}"}},
		},
		DefaultValues: map[string]any{"companyName": "ООО «Силур»"},
	}

	// В строке компании нет — подставилась общая.
	if _, err := svc.GenerateOne(ctx, tplID, "shared", map[string]any{"position": "Инженер"}, nil); err != nil {
		t.Fatalf("GenerateOne shared: %v", err)
	}
	html, err := store.Get("shared")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "ООО «Силур»") || !strings.Contains(html, "Инженер") {
		t.Errorf("render with template defaults unexpected:\n%s", html)
	}

	// Явно пустая компания в строке — тоже общая (а не скрытая строка).
	if _, err := svc.GenerateOne(ctx, tplID, "empty", map[string]any{"position": "Менеджер", "companyName": ""}, nil); err != nil {
		t.Fatalf("GenerateOne empty: %v", err)
	}
	html, err = store.Get("empty")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "ООО «Силур»") {
		t.Errorf("empty row company must fall back to template default:\n%s", html)
	}

	// Своя компания в строке побеждает общую.
	if _, err := svc.GenerateOne(ctx, tplID, "own", map[string]any{"position": "Директор", "companyName": "ООО «Другая»"}, nil); err != nil {
		t.Fatalf("GenerateOne own: %v", err)
	}
	html, err = store.Get("own")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "ООО «Другая»") || strings.Contains(html, "Силур") {
		t.Errorf("row value must override template default:\n%s", html)
	}
}

// Ключ файла — slug от email (по нему подпись забирает Thunderbird):
// для сегментной почты строка содержит только local, домен добирается
// из шаблона.
func TestDeriveKeyFromEmailAndLocal(t *testing.T) {
	cases := []struct {
		name     string
		values   map[string]any
		keyField string
		domain   string
		want     string
	}{
		{"полный email побеждает local", map[string]any{"email": "Full@Sealur.ru", "local": "ivan"}, "local", "sealur.ru", "full-sealur-ru"},
		{"local+домен из шаблона", map[string]any{"local": "ivan.petrov", "name": "Иван"}, "local", "sealur.ru", "ivan-petrov-sealur-ru"},
		{"local без домена — последний фолбэк", map[string]any{"local": "ivan.petrov"}, "local", "", "ivan-petrov"},
		{"без email и local — как раньше, по имени", map[string]any{"name": "Иван Петров"}, "", "sealur.ru", "ivan-petrov"},
		{"явный keyField=email", map[string]any{"email": "a@b.ru", "name": "Иван"}, "email", "", "a-b-ru"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := deriveKey(tc.values, tc.keyField, tc.domain); got != tc.want {
				t.Errorf("deriveKey(%+v, %q, %q) = %q, want %q", tc.values, tc.keyField, tc.domain, got, tc.want)
			}
		})
	}
}

func TestEmailDomainFromBlocks(t *testing.T) {
	cases := []struct {
		name   string
		blocks []models.TemplateBlock
		want   string
	}{
		{
			"identityCard base.email",
			[]models.TemplateBlock{{Brick: "identityCard", Enabled: true, Config: map[string]any{
				"base": map[string]any{"email": "{{local}}@sealur.ru"},
			}}},
			"sealur.ru",
		},
		{
			"ungrouped mailto href",
			[]models.TemplateBlock{{Brick: "kvRow", Enabled: true, Config: map[string]any{
				"label": "E-Mail:", "value": "{{local}}@Example.ORG", "href": "mailto:{{local}}@Example.ORG",
			}}},
			"example.org",
		},
		{
			"placeholder в домене не подходит",
			[]models.TemplateBlock{{Brick: "textRow", Enabled: true, Config: map[string]any{
				"text": "{{local}}@{{domain}}",
			}}},
			"",
		},
		{
			"нет сегментной почты",
			[]models.TemplateBlock{{Brick: "textRow", Enabled: true, Config: map[string]any{"text": "{{name}}"}}},
			"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := emailDomainFromBlocks(tc.blocks); got != tc.want {
				t.Errorf("emailDomainFromBlocks = %q, want %q", got, tc.want)
			}
		})
	}
}

// Пачка по шаблону с сегментной почтой: ключ сгенерированной подписи —
// slug от полного email, а не от голого local.
func TestGenerateBatchKeyFromLocalPlusTemplateDomain(t *testing.T) {
	svc, templates, _, _, _ := newTestService(t)
	tplID := uuid.New()
	templates.byID[tplID] = models.Template{
		ID: tplID,
		Blocks: []models.TemplateBlock{
			{InstanceID: "1", Brick: "identityCard", Enabled: true, Config: map[string]any{
				"base": map[string]any{"name": "{{name}}", "email": "{{local}}@sealur.ru"},
			}},
		},
	}

	result, err := svc.GenerateBatch(context.Background(), tplID, []Row{
		{Values: map[string]any{"name": "Иван Петров", "local": "ivan.petrov"}},
	}, "local")
	if err != nil {
		t.Fatalf("GenerateBatch: %v", err)
	}
	if len(result.Generated) != 1 || result.Generated[0] != "ivan-petrov-sealur-ru" {
		t.Fatalf("generated = %+v, want [ivan-petrov-sealur-ru]", result)
	}
}

func TestRegenerateTemplateUsesSavedValues(t *testing.T) {
	svc, templates, data, _, store := newTestService(t)
	ctx := context.Background()
	tplID := uuid.New()
	templates.byID[tplID] = testTemplate(tplID)

	dataID := uuid.New()
	data.byID[dataID] = models.SignatureData{
		ID:         dataID,
		TemplateID: &tplID,
		Values:     map[string]any{"email": "a@b.ru", "position": "Старая должность"},
	}

	if _, err := svc.GenerateOne(ctx, tplID, "a-b-ru", data.byID[dataID].Values, &dataID); err != nil {
		t.Fatalf("initial generate: %v", err)
	}

	// Шаблон поправили — перегенерация должна подхватить новые блоки,
	// но старые сохранённые значения и тот же ключ.
	templates.byID[tplID] = models.Template{
		ID: tplID,
		Blocks: []models.TemplateBlock{
			{InstanceID: "1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "{{position}}!"}},
		},
	}

	result, err := svc.RegenerateTemplate(ctx, tplID)
	if err != nil {
		t.Fatalf("RegenerateTemplate: %v", err)
	}
	if len(result.Generated) != 1 || result.Generated[0] != "a-b-ru" {
		t.Fatalf("regenerated = %+v", result)
	}
	html, err := store.Get("a-b-ru")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "Старая должность!") {
		t.Errorf("regenerated html does not reflect new template:\n%s", html)
	}
}

func TestParseCSV(t *testing.T) {
	// email больше не предзаполненное поле (карточка собирает почту
	// сегментами local@domain): в реальном импорте хендлер передаёт в
	// ParseCSV AvailableFieldSpecs(blocks), где {{email}} шаблона уже сидит
	// как пользовательское поле — здесь добавляем его вручную.
	fields := append(builder.AvailableFieldSpecs(nil), builder.FieldSpec{
		Key: "email", Label: "Почта", Group: "template", Type: builder.FieldEmail,
	})

	// Автомаппинг по ключам + BOM + пустая строка + короткая строка.
	rows, err := ParseCSV(strings.NewReader("\ufeffemail,position,extra\na@b.ru,Инженер,x\n\nc@d.ru\n"), fields, nil)
	if err != nil {
		t.Fatalf("ParseCSV auto: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].Values["email"] != "a@b.ru" || rows[0].Values["position"] != "Инженер" {
		t.Errorf("row0 values = %+v", rows[0].Values)
	}
	if rows[1].Values["position"] != "" {
		t.Errorf("short row position should be empty, got %+v", rows[1].Values)
	}
	if _, ok := rows[0].Values["extra"]; ok {
		t.Errorf("unmapped column leaked into values: %+v", rows[0].Values)
	}

	// Явный маппинг по подписям колонок.
	mapping := []ColumnMapping{{Column: "Почта", Key: "email"}, {Column: "Должность", Key: "position"}}
	rows, err = ParseCSV(strings.NewReader("Почта,Должность\na@b.ru,Инженер\n"), fields, mapping)
	if err != nil {
		t.Fatalf("ParseCSV mapping: %v", err)
	}
	if rows[0].Values["email"] != "a@b.ru" {
		t.Errorf("mapped row = %+v", rows[0].Values)
	}

	// Неизвестный ключ и отсутствующая колонка — ошибки.
	if _, err := ParseCSV(strings.NewReader("email\na@b.ru\n"), fields, []ColumnMapping{{Column: "email", Key: "nope"}}); err == nil {
		t.Error("expected error for unknown mapping key")
	}
	if _, err := ParseCSV(strings.NewReader("email\na@b.ru\n"), fields, []ColumnMapping{{Column: "missing", Key: "email"}}); err == nil {
		t.Error("expected error for missing mapping column")
	}
}
