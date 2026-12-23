package bricks

import (
	"github.com/Alexander272/generate_signature/backend/internal/models"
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
	// ThemeDefaults — дефолтная тема бэка: редактор темы показывает
	// фактические значения полей, не заданных в BlockTheme блока.
	ThemeDefaults models.Theme `json:"themeDefaults"`
}

// list отдаёт каталог кирпичиков (палитра и формы редактора),
// предзаполненные поля данных для пикеров и дефолтную тему.
func (h *Handlers) list(c *gin.Context) {
	response.SendData(c, responseBody{
		Bricks:        h.builder.Specs(),
		Fields:        builder.AvailableFieldSpecs(nil),
		ThemeDefaults: models.DefaultTheme(),
	})
}
