package templates

import (
	"errors"
	"net/http"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	templatesvc "github.com/Alexander272/generate_signature/backend/internal/services/template"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	service *templatesvc.Service
	builder *builder.BuilderService
	storage *storage.Service
}

func NewHandlers(service *templatesvc.Service, bld *builder.BuilderService, store *storage.Service) *Handlers {
	return &Handlers{service: service, builder: bld, storage: store}
}

func Register(api *gin.RouterGroup, service *templatesvc.Service, bld *builder.BuilderService, store *storage.Service) {
	h := NewHandlers(service, bld, store)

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
	}

	// Предпросмотр несохранённого шаблона (редактор, палитра кирпичиков).
	api.POST("/preview", h.preview)
}

type templateRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Blocks      []models.TemplateBlock `json:"blocks"`
	IsActive    *bool                  `json:"isActive"`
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
	return models.Template{
		ID:          id,
		Name:        r.Name,
		Description: r.Description,
		Blocks:      blocks,
		IsActive:    active,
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
		Fields:          builder.TemplateFields(tpl.Blocks),
		AvailableFields: builder.AvailableFieldSpecs(tpl.Blocks),
	})
}

type previewRequest struct {
	Blocks []models.TemplateBlock `json:"blocks" binding:"required"`
	Values map[string]any         `json:"values"`
}

type renderRequest struct {
	Values map[string]any `json:"values"`
}

type generateRequest struct {
	Values map[string]any `json:"values"`
	Key    string         `json:"key" binding:"required"`
}

// preview рендерит несохранённый шаблон по черновым значениям — в БД
// ничего не пишет.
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

	html, err := h.builder.Preview(models.DefaultTheme(), req.Blocks, req.Values)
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

	html, err := h.builder.Preview(models.DefaultTheme(), tpl.Blocks, req.Values)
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

	tpl, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}

	html, err := h.builder.Preview(models.DefaultTheme(), tpl.Blocks, req.Values)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	if err := h.storage.Save(req.Key, html); err != nil {
		if errors.Is(err, storage.ErrInvalidKey) {
			utils.SendFieldError(c, "key", err)
			return
		}
		utils.SendError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.DataResponse[gin.H]{Data: gin.H{"key": req.Key}})
}
