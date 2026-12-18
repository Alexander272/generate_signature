package services

import (
	"context"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
	"github.com/Alexander272/generate_signature/backend/internal/services/txmanager"
)

type Services struct {
	// dbPing — пинг пула БД для readiness-пробы; задаётся в NewServices из
	// репозитория (вне интерфейсов доменных сервисов).
	dbPing func(ctx context.Context) error
}

// PingDB проверяет доступность БД (readiness-проба /readyz). Без заданного
// пинга (ручная сборка Services в тестах) считается доступной.
func (s *Services) PingDB(ctx context.Context) error {
	if s.dbPing == nil {
		return nil
	}
	return s.dbPing(ctx)
}

// Deps — готовые внешние зависимости (конфиг, репозитории, keycloak),
// которые сервисы не создают сами.
type Deps struct {
	Ctx  context.Context
	Conf *config.Config
	Repo *repository.Repository
}

// NewServices собирает все сервисы, разрешая их зависимости.
func NewServices(deps *Deps) *Services {
	transaction := txmanager.New(deps.Repo.Transaction)

	return &Services{

		dbPing: deps.Repo.Ping,
	}
}
