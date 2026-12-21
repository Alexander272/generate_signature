package signatures

import (
	"net/http"

	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/utils"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	storage *storage.Service
}

func NewHandlers(store *storage.Service) *Handlers {
	return &Handlers{storage: store}
}

func Register(api *gin.RouterGroup, store *storage.Service) {
	h := NewHandlers(store)

	group := api.Group("/signatures")
	{
		group.GET("/:key", h.get)
		group.DELETE("/:key", h.deleteByKey)
	}
}

func (h *Handlers) get(c *gin.Context) {
	html, err := h.storage.Get(c.Param("key"))
	if err != nil {
		utils.SendError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *Handlers) deleteByKey(c *gin.Context) {
	if err := h.storage.Delete(c.Param("key")); err != nil {
		utils.SendError(c, err)
		return
	}
	response.SendData(c, gin.H{"status": "ok"})
}
