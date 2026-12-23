package signatures

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/generation"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	storage    *storage.Service
	generation *generation.Service
}

func NewHandlers(store *storage.Service, gen *generation.Service) *Handlers {
	return &Handlers{storage: store, generation: gen}
}

func Register(api *gin.RouterGroup, store *storage.Service, gen *generation.Service) {
	h := NewHandlers(store, gen)

	group := api.Group("/signatures")
	{
		group.GET("", h.list)
		group.POST("/zip", h.zipArchive)
		group.GET("/:key", h.get)
		group.DELETE("/:key", h.deleteByKey)
	}
	// GET /signature?email=... — для Thunderbird-плагина: подпись по
	// email сотрудника (ключ вычисляется тем же Slugify, что и при
	// генерации). Ответ: { data: { html, version } }, где version —
	// контентный хеш html (меняется при перегенерировании).
	api.GET("/signature", h.getByEmail)
}

// list возвращает записи реестра сгенерированных подписей
// (по шаблону, если задан templateId).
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

	out, err := h.generation.ListGenerated(c.Request.Context(), templateID)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	if out == nil {
		out = []models.GeneratedSignature{}
	}
	response.SendData(c, out, len(out))
}

func (h *Handlers) get(c *gin.Context) {
	html, err := h.storage.Get(c.Param("key"))
	if err != nil {
		utils.SendError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// getByEmail отдаёт подпись сотрудника по email (для Thunderbird-плагина).
func (h *Handlers) getByEmail(c *gin.Context) {
	email, ok := utils.RequireQuery(c, "email")
	if !ok {
		return
	}
	sig, err := h.generation.GetSignatureByEmail(c.Request.Context(), email)
	if err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, sig)
}

func (h *Handlers) deleteByKey(c *gin.Context) {
	if err := h.generation.DeleteGenerated(c.Request.Context(), c.Param("key")); err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, gin.H{"status": "ok"})
}

type zipRequest struct {
	Keys []string `json:"keys" binding:"required"`
}

// zipArchive собирает zip с {key}.html для перечисленных ключей.
// Любой отсутствующий ключ — 404 (пачка собирается целиком или никак).
func (h *Handlers) zipArchive(c *gin.Context) {
	var req zipRequest
	if err := utils.BindJSON(c, &req); err != nil {
		utils.SendError(c, err)
		return
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, key := range req.Keys {
		html, err := h.storage.Get(key)
		if err != nil {
			zw.Close()
			utils.SendError(c, fmt.Errorf("подпись %q: %w", key, err))
			return
		}
		w, err := zw.Create(key + ".html")
		if err != nil {
			zw.Close()
			utils.SendError(c, err)
			return
		}
		if _, err := w.Write([]byte(html)); err != nil {
			zw.Close()
			utils.SendError(c, err)
			return
		}
	}
	if err := zw.Close(); err != nil {
		utils.SendError(c, err)
		return
	}

	c.Header("Content-Disposition", `attachment; filename="signatures.zip"`)
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}
