package generation

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	services services.Generation
}

func NewHandler(services services.Generation) *Handler {
	return &Handler{services: services}
}

func Register(api *gin.RouterGroup, service services.Generation) {
	handler := NewHandler(service)

	gen := api.Group("/generation")
	{
		gen.GET("/:id", handler.getById)
		gen.POST("", handler.create)
		gen.DELETE("/:id", handler.delete)
		gen.POST("/:id/render", handler.renderById)
	}
	api.GET("/generations", handler.getAll)
}

func (h *Handler) getAll(c *gin.Context) {
	data, err := h.services.GetAll(c)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось получить список автоматизаций")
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
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось получить автоматизацию")
		return
	}
	c.JSON(http.StatusOK, response.DataResponse{Data: data})
}

func (h *Handler) create(c *gin.Context) {
	dto := &models.Generation{}
	if err := c.BindJSON(dto); err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Отправьте корректные данные")
		return
	}

	id, err := h.services.Create(c, dto)
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Не удалось сохранить автоматизацию")
		return
	}
	c.JSON(http.StatusCreated, response.IdResponse{Id: strconv.Itoa(id)})
}

func (h *Handler) delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	if err := h.services.Delete(c, id); err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось удалить автоматизацию")
		return
	}
	c.JSON(http.StatusOK, response.StatusResponse{Status: "ok"})
}

func (h *Handler) renderById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error(), "Некорректный идентификатор")
		return
	}

	zipBody, err := h.services.RenderById(c, id)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Не удалось сгенерировать подписи")
		return
	}

	fileName := fmt.Sprintf("Подписи-%d.zip", id)
	c.Writer.Header().Set("Content-Type", "application/zip")
	c.Writer.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+fileName)
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write([]byte(zipBody))
}