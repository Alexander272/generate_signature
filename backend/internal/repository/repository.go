package repository

import "database/sql"

type Repositories struct {
	Template   TemplateRepository
	Generation GenerationRepository
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		Template:   NewTemplateRepository(db),
		Generation: NewGenerationRepository(db),
	}
}
