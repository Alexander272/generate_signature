package signaturedata

import (
	"net/http"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	signaturedatasvc "github.com/Alexander272/generate_signature/backend/internal/services/signaturedata"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	service *signaturedatasvc.Service
}

func NewHandlers(service *signaturedatasvc.Service) *Handlers {
	return &Handlers{service: service}
}

func Register(api *gin.RouterGroup, service *signaturedatasvc.Service) {
	h := NewHandlers(service)

	group := api.Group("/signature-data")
	{
		group.GET("", h.list)
		group.POST("", h.create)
		group.GET("/:id", h.getByID)
		group.PUT("/:id", h.update)
		group.DELETE("/:id", h.deleteByID)
	}
}

type signatureDataRequest struct {
	TemplateID *uuid.UUID     `json:"templateId"`
	Name       string         `json:"name" binding:"required"`
	Values     map[string]any `json:"values"`
}

func (r signatureDataRequest) toModel(id uuid.UUID) models.SignatureData {
	values := r.Values
	if values == nil {
		values = map[string]any{}
	}
	return models.SignatureData{
		ID:         id,
		TemplateID: r.TemplateID,
		Name:       r.Name,
		Values:     values,
	}
}

func (h *Handlers) list(c *gin.Context) {
	var templateID *uuid.UUID
	if raw := c.Query("templateId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.SendFieldError(c, "templateId", err)
			return
		}
		templateID = &id
	}

	out, err := h.service.List(c.Request.Context(), templateID)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	if out == nil {
		out = []models.SignatureData{}
	}
	response.SendData(c, out, len(out))
}

func (h *Handlers) create(c *gin.Context) {
	var req signatureDataRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if !utils.RequireName(c, req.Name) {
		return
	}

	data := req.toModel(uuid.Nil)
	if err := h.service.Create(c.Request.Context(), &data); err != nil {
		utils.SendError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.DataResponse[models.SignatureData]{Data: data})
}

func (h *Handlers) getByID(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	data, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, *data)
}

func (h *Handlers) update(c *gin.Context) {
	id, ok := utils.ParseUUID(c, "id")
	if !ok {
		return
	}
	var req signatureDataRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if !utils.RequireName(c, req.Name) {
		return
	}

	data := req.toModel(id)
	if err := h.service.Update(c.Request.Context(), &data); err != nil {
		utils.SendError(c, err)
		return
	}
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
