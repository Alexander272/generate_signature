package bricks

import (
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	builder *builder.BuilderService
}

func NewHandlers(bld *builder.BuilderService) *Handlers {
	return &Handlers{builder: bld}
}

func Register(api *gin.RouterGroup, bld *builder.BuilderService) {
	h := NewHandlers(bld)
	api.GET("/bricks", h.list)
}

type responseBody struct {
	Bricks []builder.BrickSpec `json:"bricks"`
	Fields []builder.FieldSpec `json:"fields"`
}

// list отдаёт каталог кирпичиков (палитра и формы редактора) и
// предзаполненные поля данных, доступные для привязки в пикерах полей.
func (h *Handlers) list(c *gin.Context) {
	response.SendData(c, responseBody{
		Bricks: h.builder.Specs(),
		Fields: builder.AvailableFieldSpecs(nil),
	})
}
