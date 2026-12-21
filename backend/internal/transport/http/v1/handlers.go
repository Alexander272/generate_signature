package v1

import (
	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/v1/bricks"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/v1/signaturedata"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/v1/signatures"
	"github.com/Alexander272/generate_signature/backend/internal/transport/http/v1/templates"
	"github.com/Alexander272/generate_signature/backend/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	services *services.Services
	conf     *config.Config
	// middleware *middleware.Middleware // появится с авторизацией: тогда
	// домены ниже переедут под secure-группу (см. by-доменные Register).
}

type Deps struct {
	Services *services.Services
	Conf     *config.Config
	// Middleware *middleware.Middleware
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		services: deps.Services,
		conf:     deps.Conf,
		// middleware: deps.Middleware,
	}
}

func (h *Handler) Init(group *gin.RouterGroup) {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if err := v.RegisterValidation("enum", models.UniversalEnumValidator); err != nil {
			logger.Error("register enum validator", logger.ErrAttr(err))
		}
	}

	v1 := group.Group("/v1")

	bricks.Register(v1, h.services.Builder)
	templates.Register(v1, h.services.Template, h.services.Builder, h.services.Generation, h.services.SignatureData)
	signatures.Register(v1, h.services.Storage, h.services.Generation)
	signaturedata.Register(v1, h.services.SignatureData)
}
