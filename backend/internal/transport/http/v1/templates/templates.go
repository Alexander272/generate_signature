package templates

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/generation"
	signaturedatasvc "github.com/Alexander272/generate_signature/backend/internal/services/signaturedata"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	templatesvc "github.com/Alexander272/generate_signature/backend/internal/services/template"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	service       *templatesvc.Service
	builder       *builder.BuilderService
	generation    *generation.Service
	signatureData *signaturedatasvc.Service
}

func NewHandlers(service *templatesvc.Service, bld *builder.BuilderService, gen *generation.Service, data *signaturedatasvc.Service) *Handlers {
	return &Handlers{service: service, builder: bld, generation: gen, signatureData: data}
}

func Register(api *gin.RouterGroup, service *templatesvc.Service, bld *builder.BuilderService, gen *generation.Service, data *signaturedatasvc.Service) {
	h := NewHandlers(service, bld, gen, data)

	templates := api.Group("/templates")
	{
		templates.GET("", h.list)
		templates.POST("", h.create)
		templates.GET("/:id", h.getByID)
		templates.PUT("/:id", h.update)
		templates.DELETE("/:id", h.deleteByID)
		templates.GET("/:id/fields", h.fields)
		templates.POST("/:id/render", h.render)
		templates.POST("/:id/generate", h.generate)
		templates.POST("/:id/generate-batch", h.generateBatch)
		templates.POST("/:id/regenerate", h.regenerate)
		templates.POST("/:id/import-csv", h.importCSV)
	}

	// Предпросмотр несохранённого шаблона (редактор, палитра кирпичиков).
	api.POST("/preview", h.preview)

	// Разгруппировка готового блока в дерево кирпичиков (редактор).
	api.POST("/ungroup", h.ungroup)
}

type templateRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Blocks      []models.TemplateBlock `json:"blocks"`
	// DefaultValues — общие значения полей шаблона (companyName и т.п.),
	// подмешиваемые под значения каждой строки при рендере.
	DefaultValues map[string]any `json:"defaultValues"`
	IsActive      *bool          `json:"isActive"`
}

func (r templateRequest) toModel(id uuid.UUID) models.Template {
	active := true
	if r.IsActive != nil {
		active = *r.IsActive
	}
	blocks := r.Blocks
	if blocks == nil {
		blocks = []models.TemplateBlock{}
	}
	defaults := r.DefaultValues
	if defaults == nil {
		defaults = map[string]any{}
	}
	return models.Template{
		ID:            id,
		Name:          r.Name,
		Description:   r.Description,
		Blocks:        blocks,
		DefaultValues: defaults,
		IsActive:      active,
	}
}

func (h *Handlers) list(c *gin.Context) {
	activeOnly := c.Query("activeOnly") == "true"
	out, err := h.service.List(c.Request.Context(), activeOnly)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	if out == nil {
		out = []models.Template{}
	}
	response.SendData(c, out, len(out))
}

func (h *Handlers) create(c *gin.Context) {
	var req templateRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	if err := h.builder.ValidateTemplate(req.Blocks); err != nil {
		utils.SendFieldError(c, "blocks", err)
		return
	}

	tpl := req.toModel(uuid.Nil)
	if err := h.service.Create(c.Request.Context(), &tpl); err != nil {
		utils.SendError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.DataResponse[models.Template]{Data: tpl})
}

func (h *Handlers) getByID(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	tpl, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, *tpl)
}

func (h *Handlers) update(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req templateRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	if err := h.builder.ValidateTemplate(req.Blocks); err != nil {
		utils.SendFieldError(c, "blocks", err)
		return
	}

	tpl := req.toModel(id)
	if err := h.service.Update(c.Request.Context(), &tpl); err != nil {
		utils.SendError(c, err)
		return
	}
	// Update в репозитории не возвращает обновлённые timestamps — перечитаем.
	saved, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, *saved)
}

func (h *Handlers) deleteByID(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, gin.H{"status": "ok"})
}

type fieldsResponse struct {
	// Fields — поля, фактически привязанные в шаблоне (форма заполнения).
	Fields []builder.FieldSpec `json:"fields"`
	// AvailableFields — всё, что можно выбрать в пикерах редактора.
	AvailableFields []builder.FieldSpec `json:"availableFields"`
}

func (h *Handlers) fields(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	tpl, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, fieldsResponse{
		Fields:          builder.TemplateFieldsWithDefaults(tpl.Blocks, tpl.DefaultValues),
		AvailableFields: builder.AvailableFieldSpecs(tpl.Blocks),
	})
}

type ungroupRequest struct {
	Block models.TemplateBlock `json:"block" binding:"required"`
}

// ungroup разворачивает готовый блок (например, identityCard) в дерево
// кирпичиков для конструктора; блоки без пресета-дерева — 400.
func (h *Handlers) ungroup(c *gin.Context) {
	var req ungroupRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	tree, err := h.builder.Ungroup(req.Block)
	if err != nil {
		utils.SendFieldError(c, "block", err)
		return
	}
	response.SendData(c, tree)
}

type previewRequest struct {
	Blocks []models.TemplateBlock `json:"blocks" binding:"required"`
	Values map[string]any         `json:"values"`
	// DefaultValues — общие значения черновика шаблона (как
	// Template.DefaultValues у сохранённого): подмешиваются под Values.
	DefaultValues map[string]any `json:"defaultValues"`
}

type renderRequest struct {
	Values map[string]any `json:"values"`
}

type generateRequest struct {
	Values map[string]any `json:"values"`
	Key    string         `json:"key" binding:"required"`
}

// preview рендерит несохранённый шаблон по черновым значениям — в БД
// ничего не пишет. Поля без явного значения добиваются демо-значениями
// бэка (SampleValuesFor): превью конструктора показывает все строки и
// bool-привязки (напр. иконки мессенджеров), а фронт демо-данные не знает.
// Слои (слабый → сильный): демо < DefaultValues черновика < Values;
// пустое значение слоя не перекрывает нижний (MergeValues), явный
// false у bool — перекрывает ("false" непусто). Реальный /render и
// generation демо НЕ подмешивают.
func (h *Handlers) preview(c *gin.Context) {
	var req previewRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	if err := h.builder.ValidateTemplate(req.Blocks); err != nil {
		utils.SendFieldError(c, "blocks", err)
		return
	}

	values := builder.MergeValues(builder.SampleValuesFor(req.Blocks), builder.MergeValues(req.DefaultValues, req.Values))
	html, err := h.builder.Preview(models.DefaultTheme(), req.Blocks, values)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *Handlers) render(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req renderRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}

	tpl, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}

	html, err := h.builder.Preview(models.DefaultTheme(), tpl.Blocks, builder.MergeValues(tpl.DefaultValues, req.Values))
	if err != nil {
		utils.SendError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// generate рендерит подпись по сохранённому шаблону и кладёт HTML в
// файловое хранилище по ключу; отдать её обратно можно
// GET /signatures/:key (пакет signatures).
func (h *Handlers) generate(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req generateRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}

	key, err := h.generation.GenerateOne(c.Request.Context(), id, req.Key, req.Values, nil)
	if err != nil {
		if errors.Is(err, storage.ErrInvalidKey) {
			utils.SendFieldError(c, "key", err)
			return
		}
		utils.SendError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.DataResponse[gin.H]{Data: gin.H{"key": key}})
}

func decodeMapping(raw string, out *[]generation.ColumnMapping) error {
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		return fmt.Errorf("некорректный JSON в mapping: %w", err)
	}
	return nil
}

type generateBatchRequest struct {
	// SignatureDataIDs — сохранённые наборы значений для генерации.
	SignatureDataIDs []uuid.UUID `json:"signatureDataIds"`
	// Rows — ad-hoc строки значений из UI-таблицы (без сохранения).
	Rows []struct {
		Values map[string]any `json:"values"`
	} `json:"rows"`
	// KeyField — поле, из которого выводится ключ файла (slug).
	KeyField string `json:"keyField"`
}

// generateBatch генерирует подписи пачкой: по сохранённым наборам
// (signatureDataIds) и/или ad-hoc строкам (rows). Ошибки по отдельным
// строкам возвращаются в failed, не прерывая пачку.
func (h *Handlers) generateBatch(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req generateBatchRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	if len(req.SignatureDataIDs) == 0 && len(req.Rows) == 0 {
		utils.SendFieldError(c, "rows", fmt.Errorf("не заданы строки: ни одной записи в signatureDataIds/rows"))
		return
	}

	rows := []generation.Row{}
	for _, row := range req.Rows {
		rows = append(rows, generation.Row{Values: row.Values})
	}

	// ID загруженных записей собираем отдельно, чтобы отсутствующие не
	// прерывали пачку.
	batch := &generation.BatchResult{
		TemplateID: id,
		Generated:  []string{},
		Failed:     []generation.Failure{},
	}
	savedRows := []generation.Row{}
	for _, dataID := range req.SignatureDataIDs {
		data, err := h.signatureData.GetByID(c.Request.Context(), dataID)
		if err != nil {
			batch.Failed = append(batch.Failed, generation.Failure{
				Index:           len(rows) + len(savedRows),
				SignatureDataID: &dataID,
				Error:           err.Error(),
			})
			continue
		}
		savedRows = append(savedRows, generation.Row{Values: data.Values, SignatureDataID: &data.ID})
	}

	result, err := h.generation.GenerateBatch(c.Request.Context(), id, append(savedRows, rows...), req.KeyField)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	result.Failed = append(batch.Failed, result.Failed...)
	response.SendData(c, *result)
}

// regenerate перегенерирует все подписи шаблона из реестра по
// сохранённым значениям (после правки шаблона).
func (h *Handlers) regenerate(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.generation.RegenerateTemplate(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, *result)
}

type importCSVFailure struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

type importCSVResponse struct {
	Created    []models.SignatureData  `json:"created"`
	Count      int                     `json:"count"`
	Failed     []importCSVFailure      `json:"failed"`
	Generation *generation.BatchResult `json:"generation,omitempty"`
}

const maxCSVSize = 10 << 20 // 10 МиБ

// importCSV принимает multipart-файл CSV: строки сопоставляются полям
// шаблона (formField "mapping" — JSON [{column,key}], без него — по
// заголовкам) и сохраняются как SignatureData. При generate=1 следом
// генерируются подписи по импортированным строкам.
func (h *Handlers) importCSV(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	tpl, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		utils.SendFieldError(c, "file", err)
		return
	}
	if fileHeader.Size > maxCSVSize {
		utils.SendFieldError(c, "file", fmt.Errorf("файл превышает лимит %d байт", int64(maxCSVSize)))
		return
	}

	var mapping []generation.ColumnMapping
	if raw := c.PostForm("mapping"); raw != "" {
		if err := decodeMapping(raw, &mapping); err != nil {
			utils.SendFieldError(c, "mapping", err)
			return
		}
	}

	file, err := fileHeader.Open()
	if err != nil {
		utils.SendFieldError(c, "file", err)
		return
	}
	defer file.Close()

	fields := builder.AvailableFieldSpecs(tpl.Blocks)
	rows, err := generation.ParseCSV(file, fields, mapping)
	if err != nil {
		utils.SendFieldError(c, "file", err)
		return
	}

	resp := importCSVResponse{
		Created: []models.SignatureData{},
		Failed:  []importCSVFailure{},
	}
	// Строки сохраняем как распарсены (разреженно): общие значения шаблона
	// в них не впечатываем — на рендере их подмешает generation.render из
	// Template.DefaultValues, поэтому правка общих значений в шаблоне
	// обновит и уже импортированные подписи при перегенерации.
	genRows := []generation.Row{}
	for i, row := range rows {
		data := &models.SignatureData{
			TemplateID: &id,
			Name:       generation.DisplayName(row.Values, i),
			Values:     row.Values,
		}
		if err := h.signatureData.Create(c.Request.Context(), data); err != nil {
			resp.Failed = append(resp.Failed, importCSVFailure{Index: i, Error: err.Error()})
			continue
		}
		resp.Created = append(resp.Created, *data)
		genRows = append(genRows, generation.Row{Values: row.Values, SignatureDataID: &data.ID})
	}
	resp.Count = len(resp.Created)

	if c.PostForm("generate") == "1" || c.PostForm("generate") == "true" {
		keyField := c.PostForm("keyField")
		result, err := h.generation.GenerateBatch(c.Request.Context(), id, genRows, keyField)
		if err != nil {
			utils.SendError(c, err)
			return
		}
		resp.Generation = result
	}

	c.JSON(http.StatusOK, response.DataResponse[importCSVResponse]{Data: resp})
}
