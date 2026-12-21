package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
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
	svc := &services.Services{
		Builder:       bld,
		Template:      templatesvc.New(newFakeTemplateRepo(), bld),
		SignatureData: signaturedatasvc.New(newFakeSignatureDataRepo()),
		Storage:       store,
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
	Bricks []builder.BrickSpec `json:"bricks"`
	Fields []builder.FieldSpec `json:"fields"`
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
