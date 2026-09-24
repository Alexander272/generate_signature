package template

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/pkg/logger"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	services services.Template
}

type renderRequest struct {
	TemplateId int                    `json:"templateId"`
	Structure  json.RawMessage        `json:"structure"`
	Values     map[string]interface{} `json:"values"`
}

func NewHandler(services services.Template) *Handler {
	return &Handler{services: services}
}

func Register(api *gin.RouterGroup, service services.Template) {
	handler := NewHandler(service)

	templates := api.Group("/templates")
	{
		templates.GET("", handler.getAll)
	}
	template := api.Group("/template")
	{
		template.GET("/:id", handler.getById)
		template.POST("", handler.create)
		template.PUT("/:id", handler.update)
		template.DELETE("/:id", handler.delete)
		template.POST("/:id/render", handler.renderById)
	}
	sign := api.Group("/signature")
	{
		sign.POST("/render", handler.renderBlocks)
		sign.POST("/file", handler.bulkFromFile)
	}
}

func (h *Handler) getAll(c *gin.Context) {
	data, err := h.services.GetAll(c)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось получить список шаблонов")
		return
	}
	c.JSON(http.StatusOK, response.DataResponse{Data: data, Total: len(data)})
}

func (h *Handler) getById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	data, err := h.services.GetById(c, id)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось получить шаблон")
		return
	}
	c.JSON(http.StatusOK, response.DataResponse{Data: data})
}

func (h *Handler) create(c *gin.Context) {
	dto := &models.Template{}
	if err := c.BindJSON(dto); err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Отправьте корректные данные")
		return
	}

	id, err := h.services.Create(c, dto)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось создать шаблон")
		return
	}
	c.JSON(http.StatusCreated, response.IdResponse{Id: strconv.Itoa(id)})
}

func (h *Handler) update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	dto := &models.Template{}
	if err := c.BindJSON(dto); err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Отправьте корректные данные")
		return
	}

	if err := h.services.Update(c, id, dto); err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось обновить шаблон")
		return
	}
	c.JSON(http.StatusOK, response.StatusResponse{Status: "ok"})
}

func (h *Handler) delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	logger.Debug("delete template", logger.StringAttr("id", strconv.Itoa(id)))

	if err := h.services.Delete(c, id); err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось удалить шаблон")
		return
	}
	c.JSON(http.StatusOK, response.StatusResponse{Status: "ok"})
}

// renderById рендерит сохранённый шаблон с переданными значениями переменных.
func (h *Handler) renderById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	dto := &renderRequest{}
	_ = c.BindJSON(dto)

	body, err := h.services.RenderById(c, id, dto.Values)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось отрендерить шаблон")
		return
	}
	c.Writer.Header().Set("Content-Type", "text/html")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(body))
}

func (h *Handler) bulkFromFile(c *gin.Context) {
	templateId, err := strconv.Atoi(c.Query("templateId"))
	if err != nil || templateId == 0 {
		response.NewErrorResponse(c, http.StatusBadRequest, "invalid templateId", "Укажите шаблон")
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Файл не получен")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Не удалось прочитать файл")
		return
	}

	// Маппинг колонок CSV -> переменных.
	var mapping []models.CSVMapping
	if rawMapping := c.PostForm("mapping"); rawMapping != "" {
		if err := json.Unmarshal([]byte(rawMapping), &mapping); err != nil {
			response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный маппинг")
			return
		}
	}

	zipBody, err := h.services.RenderCSV(c, templateId, bytes.NewBuffer(data), mapping)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось обработать файл")
		return
	}

	fileName := fmt.Sprintf("Подписи-%s.zip", time.Now().Format("2006-01-02"))
	c.Writer.Header().Set("Content-Type", "application/zip")
	c.Writer.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+fileName)
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(zipBody))
}

func (h *Handler) renderBlocks(c *gin.Context) {
	dto := &renderRequest{}
	if err := c.BindJSON(dto); err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Отправьте корректные данные")
		return
	}

	var body string
	var err error
	if dto.Structure != nil {
		body, err = h.services.RenderBlocks(c, dto.Structure, dto.Values)
	} else if dto.TemplateId != 0 {
		body, err = h.services.RenderById(c, dto.TemplateId, dto.Values)
	} else {
		response.NewErrorResponse(c, http.StatusBadRequest, "empty data", "Отправьте корректные данные")
		return
	}

	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось отрендерить подпись")
		return
	}
	c.Writer.Header().Set("Content-Type", "text/html")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(body))
}