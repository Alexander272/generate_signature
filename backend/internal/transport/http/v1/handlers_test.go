package v1

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/generation"
	signaturedatasvc "github.com/Alexander272/generate_signature/backend/internal/services/signaturedata"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	templatesvc "github.com/Alexander272/generate_signature/backend/internal/services/template"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// --- фейковые репозитории (in-memory) ---

type fakeTemplateRepo struct{ byID map[uuid.UUID]models.Template }

func newFakeTemplateRepo() *fakeTemplateRepo {
	return &fakeTemplateRepo{byID: map[uuid.UUID]models.Template{}}
}

func (f *fakeTemplateRepo) Create(_ context.Context, tpl *models.Template) error {
	for _, existing := range f.byID {
		if strings.EqualFold(existing.Name, tpl.Name) {
			return fmt.Errorf("create: %w: %w", models.ErrSignatureTemplateNameExists, fmt.Errorf("dup"))
		}
	}
	tpl.ID = uuid.New()
	f.byID[tpl.ID] = *tpl
	return nil
}
func (f *fakeTemplateRepo) GetByID(_ context.Context, id uuid.UUID) (*models.Template, error) {
	tpl, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("template %s: %w", id, pgx.ErrNoRows)
	}
	return &tpl, nil
}
func (f *fakeTemplateRepo) List(_ context.Context, activeOnly bool) ([]models.Template, error) {
	var out []models.Template
	for _, tpl := range f.byID {
		if !activeOnly || tpl.IsActive {
			out = append(out, tpl)
		}
	}
	return out, nil
}
func (f *fakeTemplateRepo) Update(_ context.Context, tpl *models.Template) error {
	if _, ok := f.byID[tpl.ID]; !ok {
		return fmt.Errorf("template %s not found", tpl.ID)
	}
	f.byID[tpl.ID] = *tpl
	return nil
}
func (f *fakeTemplateRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.byID, id)
	return nil
}

type fakeSignatureDataRepo struct {
	byID map[uuid.UUID]models.SignatureData
}

func newFakeSignatureDataRepo() *fakeSignatureDataRepo {
	return &fakeSignatureDataRepo{byID: map[uuid.UUID]models.SignatureData{}}
}
func (f *fakeSignatureDataRepo) Create(_ context.Context, d *models.SignatureData) error {
	d.ID = uuid.New()
	f.byID[d.ID] = *d
	return nil
}
func (f *fakeSignatureDataRepo) GetByID(_ context.Context, id uuid.UUID) (*models.SignatureData, error) {
	d, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("signature data %s: %w", id, pgx.ErrNoRows)
	}
	return &d, nil
}
func (f *fakeSignatureDataRepo) List(_ context.Context, templateID *uuid.UUID) ([]models.SignatureData, error) {
	var out []models.SignatureData
	for _, d := range f.byID {
		if templateID == nil || (d.TemplateID != nil && *d.TemplateID == *templateID) {
			out = append(out, d)
		}
	}
	return out, nil
}
func (f *fakeSignatureDataRepo) Update(_ context.Context, d *models.SignatureData) error {
	f.byID[d.ID] = *d
	return nil
}
func (f *fakeSignatureDataRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.byID, id)
	return nil
}

type fakeGeneratedRepo struct {
	byKey map[string]models.GeneratedSignature
}

func newFakeGeneratedRepo() *fakeGeneratedRepo {
	return &fakeGeneratedRepo{byKey: map[string]models.GeneratedSignature{}}
}
func (f *fakeGeneratedRepo) Upsert(_ context.Context, g *models.GeneratedSignature) error {
	if existing, ok := f.byKey[g.Key]; ok {
		g.ID = existing.ID
	} else {
		g.ID = uuid.New()
	}
	f.byKey[g.Key] = *g
	return nil
}
func (f *fakeGeneratedRepo) GetByKey(_ context.Context, key string) (*models.GeneratedSignature, error) {
	g, ok := f.byKey[key]
	if !ok {
		return nil, fmt.Errorf("generated %q: %w", key, pgx.ErrNoRows)
	}
	return &g, nil
}
func (f *fakeGeneratedRepo) List(_ context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error) {
	var out []models.GeneratedSignature
	for _, g := range f.byKey {
		if templateID == nil || g.TemplateID == *templateID {
			out = append(out, g)
		}
	}
	return out, nil
}
func (f *fakeGeneratedRepo) DeleteByKey(_ context.Context, key string) error {
	if _, ok := f.byKey[key]; !ok {
		return fmt.Errorf("generated %q: %w", key, pgx.ErrNoRows)
	}
	delete(f.byKey, key)
	return nil
}

// --- сборка движка ---

func newTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	bld, err := builder.NewBuilderService()
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.New(t.TempDir(), 0)
	if err != nil {
		t.Fatal(err)
	}
	tplSvc := templatesvc.New(newFakeTemplateRepo(), bld)
	dataSvc := signaturedatasvc.New(newFakeSignatureDataRepo())
	svc := &services.Services{
		Builder:       bld,
		Template:      tplSvc,
		SignatureData: dataSvc,
		Storage:       store,
		Generation:    generation.New(tplSvc, dataSvc, bld, store, newFakeGeneratedRepo()),
	}

	h := NewHandler(Deps{Services: svc, Conf: &config.Config{}})
	engine := gin.New()
	h.Init(engine.Group("/api"))
	return engine
}

func do(t *testing.T, engine *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type bricksResp struct {
	Bricks        []builder.BrickSpec `json:"bricks"`
	Fields        []builder.FieldSpec `json:"fields"`
	ThemeDefaults models.Theme        `json:"themeDefaults"`
}

type fieldsResp struct {
	Fields          []builder.FieldSpec `json:"fields"`
	AvailableFields []builder.FieldSpec `json:"availableFields"`
}

func decodeData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var resp struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp.Data
}

func TestBricksAndTemplateFlow(t *testing.T) {
	engine := newTestEngine(t)

	// Каталог кирпичиков.
	rec := do(t, engine, http.MethodGet, "/api/v1/bricks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET bricks: %d %s", rec.Code, rec.Body.String())
	}
	bricks := decodeData[bricksResp](t, rec)
	if len(bricks.Bricks) == 0 || len(bricks.Fields) == 0 {
		t.Fatalf("empty catalog: %+v", bricks)
	}
	if want := models.DefaultTheme(); bricks.ThemeDefaults != want {
		t.Errorf("themeDefaults = %+v, want DefaultTheme %+v", bricks.ThemeDefaults, want)
	}

	// Создание шаблона с невалидным кирпичиком — 400 до репозитория.
	badBody := `{"name":"Плохой","blocks":[{"instanceId":"1","brick":"noSuchBrick","enabled":true}]}`
	rec = do(t, engine, http.MethodPost, "/api/v1/templates", badBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create invalid template: %d %s", rec.Code, rec.Body.String())
	}

	// Валидный шаблон.
	body := `{"name":"Стандартный","isActive":true,"blocks":[
		{"instanceId":"1","brick":"identityCard","enabled":true},
		{"instanceId":"2","brick":"kvRow","enabled":true,"config":{"label":"Должность:","value":"{{position}}"}}
	]}`
	rec = do(t, engine, http.MethodPost, "/api/v1/templates", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create template: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)
	if tpl.ID == uuid.Nil {
		t.Fatal("created template has empty id")
	}

	// Дубликат названия (другой регистр) — 409.
	rec = do(t, engine, http.MethodPost, "/api/v1/templates", `{"name":"стандартный","blocks":[]}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate name: %d %s", rec.Code, rec.Body.String())
	}

	// Поля шаблона: position — пользовательская переменная из kvRow.
	rec = do(t, engine, http.MethodGet, "/api/v1/templates/"+tpl.ID.String()+"/fields", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("template fields: %d %s", rec.Code, rec.Body.String())
	}
	fr := decodeData[fieldsResp](t, rec)
	foundPosition := false
	for _, f := range fr.Fields {
		if f.Key == "position" {
			foundPosition = true
		}
	}
	if !foundPosition {
		t.Errorf("position not derived from template blocks: %+v", fr.Fields)
	}
}

func TestPreviewRenderGenerateFlow(t *testing.T) {
	engine := newTestEngine(t)

	// Предпросмотр несохранённого шаблона.
	previewBody := `{"blocks":[
		{"instanceId":"1","brick":"kvRow","enabled":true,"config":{"label":"E-Mail:","value":"{{email}}","href":"mailto:{{email}}"}}
	],"values":{"email":"preview@sealur.ru"}}`
	rec := do(t, engine, http.MethodPost, "/api/v1/preview", previewBody)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "preview@sealur.ru") {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}

	// Создаём шаблон, рендерим по id и генерируем в хранилище.
	rec = do(t, engine, http.MethodPost, "/api/v1/templates",
		`{"name":"Для рендера","blocks":[{"instanceId":"1","brick":"textRow","enabled":true,"config":{"text":"{{greeting}}"}}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)

	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/render", `{"values":{"greeting":"Здравствуйте!"}}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Здравствуйте!") {
		t.Fatalf("render: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/generate",
		`{"key":"ivanov","values":{"greeting":"С уважением!"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("generate: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, engine, http.MethodGet, "/api/v1/signatures/ivanov", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "С уважением!") {
		t.Fatalf("get generated signature: %d %s", rec.Code, rec.Body.String())
	}

	// Некорректный ключ хранилища (".." внутри сегмента) — 400.
	rec = do(t, engine, http.MethodGet, "/api/v1/signatures/evil..key", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("traversal key: %d %s", rec.Code, rec.Body.String())
	}

	// Отсутствующая подпись — 404.
	rec = do(t, engine, http.MethodGet, "/api/v1/signatures/missing-key", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing signature: %d %s", rec.Code, rec.Body.String())
	}
}

// /preview без явных значений добивает демо-значения бэка (SampleValuesFor):
// bool-привязка к полю строки показывает иконки мессенджеров, а явный
// false в values их прячет. Реальный /render демо не подмешивает.
func TestPreviewUsesBackendSamples(t *testing.T) {
	engine := newTestEngine(t)
	blocks := `[{"instanceId":"1","brick":"kvRow","enabled":true,"config":{"label":"Моб.тел.:","value":"{{mobile}}","hasTelegram":"{{hasTelegram}}","hasWhatsApp":"{{hasWhatsApp}}"}}]`

	rec := do(t, engine, http.MethodPost, "/api/v1/preview", `{"blocks":`+blocks+`}`)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "+7 (999) 999-99-99") || !strings.Contains(body, "cdn.simpleicons.org/telegram") || !strings.Contains(body, "cdn.simpleicons.org/whatsapp") {
		t.Fatalf("preview without values (samples): %d %s", rec.Code, body)
	}

	rec = do(t, engine, http.MethodPost, "/api/v1/preview",
		`{"blocks":`+blocks+`,"values":{"mobile":"+7 (900) 111-22-33","hasTelegram":false,"hasWhatsApp":false}}`)
	body = rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "+7 (900) 111-22-33") || strings.Contains(body, "cdn.simpleicons.org") {
		t.Fatalf("preview with explicit false must hide icons: %d %s", rec.Code, body)
	}

	// /render сохранённого шаблона демо не знает: без значений строка пуста.
	rec = do(t, engine, http.MethodPost, "/api/v1/templates", `{"name":"Без демо","blocks":`+blocks+`}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)
	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/render", `{"values":{}}`)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "999-99-99") || strings.Contains(rec.Body.String(), "cdn.simpleicons.org") {
		t.Fatalf("render must not use samples: %d %s", rec.Code, rec.Body.String())
	}
}

// Общие значения шаблона: сохраняются при создании, отдаются в /fields и
// подмешиваются на render/preview, когда в строке значения нет.
func TestTemplateDefaultValuesFlow(t *testing.T) {
	engine := newTestEngine(t)

	rec := do(t, engine, http.MethodPost, "/api/v1/templates",
		`{"name":"С общими значениями","defaultValues":{"companyName":"ООО «Силур»","companyWebsite":"https://sealur.ru"},"blocks":[
			{"instanceId":"1","brick":"textRow","enabled":true,"config":{"text":"{{position}} · {{companyName}}"}},
			{"instanceId":"2","brick":"kvRow","enabled":true,"config":{"label":"Сайт:","value":"{{companyWebsite}}","href":"{{companyWebsite}}"}}
		]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)
	if tpl.DefaultValues["companyName"] != "ООО «Силур»" {
		t.Fatalf("defaultValues not persisted: %+v", tpl.DefaultValues)
	}

	// Поля шаблона несут Default из общих значений.
	rec = do(t, engine, http.MethodGet, "/api/v1/templates/"+tpl.ID.String()+"/fields", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("fields: %d %s", rec.Code, rec.Body.String())
	}
	fr := decodeData[fieldsResp](t, rec)
	foundDefault := false
	for _, f := range fr.Fields {
		if f.Key == "companyName" && f.Default == "ООО «Силур»" {
			foundDefault = true
		}
	}
	if !foundDefault {
		t.Errorf("companyName field default missing: %+v", fr.Fields)
	}

	// Render по id: в строке только должность — компания и сайт из шаблона.
	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/render", `{"values":{"position":"Инженер"}}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ООО «Силур»") || !strings.Contains(rec.Body.String(), "https://sealur.ru") {
		t.Fatalf("render with defaults: %d %s", rec.Code, rec.Body.String())
	}

	// Preview несохранённого шаблона принимает defaultValues черновика.
	rec = do(t, engine, http.MethodPost, "/api/v1/preview",
		`{"blocks":[{"instanceId":"1","brick":"textRow","enabled":true,"config":{"text":"{{position}} · {{companyName}}"}}],"values":{"position":"Менеджер"},"defaultValues":{"companyName":"ООО «Силур»"}}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ООО «Силур»") {
		t.Fatalf("preview with defaults: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSignatureDataCRUDAndErrors(t *testing.T) {
	engine := newTestEngine(t)

	rec := do(t, engine, http.MethodPost, "/api/v1/signature-data",
		`{"name":"Иванов","values":{"email":"ivanov@sealur.ru","position":"Инженер"}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create data: %d %s", rec.Code, rec.Body.String())
	}
	data := decodeData[models.SignatureData](t, rec)
	if data.Values["email"] != "ivanov@sealur.ru" {
		t.Fatalf("values not stored: %+v", data.Values)
	}

	rec = do(t, engine, http.MethodGet, "/api/v1/signature-data/"+data.ID.String(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get data: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, engine, http.MethodDelete, "/api/v1/signature-data/"+data.ID.String(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete data: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(t, engine, http.MethodGet, "/api/v1/signature-data/"+data.ID.String(), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted data: %d %s", rec.Code, rec.Body.String())
	}

	// Невалидный uuid в пути — 400, отсутствующий шаблон — 404.
	rec = do(t, engine, http.MethodGet, "/api/v1/templates/not-a-uuid", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid uuid: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(t, engine, http.MethodGet, "/api/v1/templates/"+uuid.NewString(), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing template: %d %s", rec.Code, rec.Body.String())
	}
}

type importCSVResp struct {
	Created []models.SignatureData `json:"created"`
	Count   int                    `json:"count"`
}

func TestCSVImportBatchAndZip(t *testing.T) {
	engine := newTestEngine(t)

	rec := do(t, engine, http.MethodPost, "/api/v1/templates",
		`{"name":"Пакетный","blocks":[
			{"instanceId":"1","brick":"textRow","enabled":true,"config":{"text":"{{position}}"}},
			{"instanceId":"2","brick":"kvRow","enabled":true,"config":{"label":"E-Mail:","value":"{{email}}","href":"mailto:{{email}}"}}
		]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create template: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)

	// Импорт CSV: заголовки совпадают с ключами полей.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "signatures.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte("email,position\nivanov@sealur.ru,Инженер\npetrova@sealur.ru,Менеджер\n")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/import-csv", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec2 := httptest.NewRecorder()
	engine.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Fatalf("import csv: %d %s", rec2.Code, rec2.Body.String())
	}
	imp := decodeData[importCSVResp](t, rec2)
	if imp.Count != 2 || len(imp.Created) != 2 {
		t.Fatalf("import created = %+v", imp)
	}

	// Пакетная генерация по сохранённым записям, ключ — slug из email.
	ids := []string{imp.Created[0].ID.String(), imp.Created[1].ID.String()}
	batchBody := fmt.Sprintf(`{"signatureDataIds":[%q,%q],"keyField":"email"}`, ids[0], ids[1])
	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/generate-batch", batchBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("generate-batch: %d %s", rec.Code, rec.Body.String())
	}
	batch := decodeData[generation.BatchResult](t, rec)
	if strings.Join(batch.Generated, ",") != "ivanov-sealur-ru,petrova-sealur-ru" {
		t.Fatalf("generated keys = %v (failed=%+v)", batch.Generated, batch.Failed)
	}

	// Реестр: список по шаблону.
	rec = do(t, engine, http.MethodGet, "/api/v1/signatures?templateId="+tpl.ID.String(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list generated: %d %s", rec.Code, rec.Body.String())
	}
	entries := decodeData[[]models.GeneratedSignature](t, rec)
	if len(entries) != 2 {
		t.Fatalf("registry entries = %d, want 2: %+v", len(entries), entries)
	}

	// Zip пачки.
	rec = do(t, engine, http.MethodPost, "/api/v1/signatures/zip", `{"keys":["ivanov-sealur-ru","petrova-sealur-ru"]}`)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("zip: %d %s %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("zip entries = %d, want 2", len(zr.File))
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(rc)
	rc.Close()
	if !strings.Contains(string(content), "Инженер") {
		t.Errorf("first zip entry unexpected: %s", content)
	}
}

func TestUngroupEndpoint(t *testing.T) {
	engine := newTestEngine(t)

	body := `{"block":{"instanceId":"id1","brick":"identityCard","enabled":true,"config":{"greeting":"С уважение,"}}}`
	rec := do(t, engine, http.MethodPost, "/api/v1/ungroup", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("ungroup: %d %s", rec.Code, rec.Body.String())
	}
	tree := decodeData[models.TemplateBlock](t, rec)
	if tree.Brick != "twoColumns" || len(tree.Columns) != 2 {
		t.Fatalf("ungrouped = %+v, want twoColumns with 2 columns", tree)
	}

	// Блок без пресета — 400.
	rec = do(t, engine, http.MethodPost, "/api/v1/ungroup",
		`{"block":{"instanceId":"x","brick":"numberedCard","enabled":true}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ungroup non-preset: %d %s", rec.Code, rec.Body.String())
	}
}

// signatureByEmail проверяет эндпоинт плагина Thunderbird: подпись по
// email сотрудника и контентный хеш (version) для отслеживания изменений.
func TestSignatureByEmail(t *testing.T) {
	engine := newTestEngine(t)

	rec := do(t, engine, http.MethodPost, "/api/v1/templates",
		`{"name":"Для плагина","blocks":[{"instanceId":"1","brick":"kvRow","enabled":true,"config":{"label":"E-Mail:","value":"{{email}}","href":"mailto:{{email}}"}}]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create template: %d %s", rec.Code, rec.Body.String())
	}
	tpl := decodeData[models.Template](t, rec)

	// Ключ выводится из email (deriveKey), как при генерации пачки.
	rec = do(t, engine, http.MethodPost, "/api/v1/templates/"+tpl.ID.String()+"/generate-batch",
		`{"rows":[{"values":{"email":"ivanov@sealur.ru"}}],"keyField":"email"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("generate-batch: %d %s", rec.Code, rec.Body.String())
	}
	batch := decodeData[generation.BatchResult](t, rec)
	if len(batch.Generated) != 1 || batch.Generated[0] != "ivanov-sealur-ru" {
		t.Fatalf("generated = %v (failed=%+v), want [ivanov-sealur-ru]", batch.Generated, batch.Failed)
	}

	// Подпись находится по email; version — sha256 от HTML.
	rec = do(t, engine, http.MethodGet, "/api/v1/signature?email=ivanov@sealur.ru", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("by email: %d %s", rec.Code, rec.Body.String())
	}
	sig := decodeData[signatureByEmailResp](t, rec)
	if !strings.Contains(sig.HTML, "ivanov@sealur.ru") {
		t.Errorf("html не содержит email: %s", sig.HTML)
	}
	sum := sha256.Sum256([]byte(sig.HTML))
	if want := hex.EncodeToString(sum[:]); sig.Version != want {
		t.Errorf("version = %q, want sha256 %q", sig.Version, want)
	}

	// Регистр и пробелы по краям не важны: ключ тот же.
	rec = do(t, engine, http.MethodGet, "/api/v1/signature?email=%20IVANOV@Sealur.RU%20", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("by email (case/space): %d %s", rec.Code, rec.Body.String())
	}
	if got := decodeData[signatureByEmailResp](t, rec); got.Version != sig.Version {
		t.Errorf("version для другого регистра = %q, want %q", got.Version, sig.Version)
	}

	// Пустой email — 400, отсутствующая подпись — 404.
	rec = do(t, engine, http.MethodGet, "/api/v1/signature", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty email: %d %s", rec.Code, rec.Body.String())
	}
	// Ошибка обязательного параметра остаётся полевой: field=email.
	var errResp response.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if len(errResp.Fields) != 1 || errResp.Fields[0].Field != "email" {
		t.Errorf("fields = %+v, want ошибку по полю email", errResp.Fields)
	}
	rec = do(t, engine, http.MethodGet, "/api/v1/signature?email=nobody@sealur.ru", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing signature: %d %s", rec.Code, rec.Body.String())
	}
}

type signatureByEmailResp struct {
	HTML    string `json:"html"`
	Version string `json:"version"`
}
