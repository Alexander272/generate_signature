package services

import "github.com/Alexander272/generate_signature/backend/internal/repository"

type Services struct {
	Template   Template
	Generation Generation
	Render     Render
}

type Deps struct {
	Repos *repository.Repositories
}

func NewServices(deps *Deps) *Services {
	render := NewRenderService()

	var template Template = nil
	if deps != nil && deps.Repos != nil {
		template = NewTemplateService(deps.Repos.Template, render)
	}

	generation := NewGenerationService(deps.Repos.Generation, deps.Repos.Template, render)

	return &Services{
		Template:   template,
		Generation: generation,
		Render:     render,
	}
}
