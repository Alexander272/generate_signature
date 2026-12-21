package handlers

import (
	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	services *services.Services
	conf     *config.Config
	// middleware *middleware.Middleware
}

type Deps struct {
	Services *services.Services
	Conf     *config.Config
	// Middleware *middleware.Middleware
}

func NewHandler(deps *Deps) *Handler {
	return &Handler{
		services: deps.Services,
		conf:     deps.Conf,
		// middleware: deps.Middleware,
	}
}

func (h *Handler) Init(group *gin.RouterGroup) {
	_ = group.Group("/v1") // доменные роуты появятся здесь; группа пока пустая

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		err := v.RegisterValidation("enum", models.UniversalEnumValidator)
		if err != nil {
			logger.Error("register enum validator", logger.ErrAttr(err))
		}
	}

}
