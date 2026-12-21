package services

import (
	"context"
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/Alexander272/generate_signature/backend/internal/services/generation"
	signaturedatasvc "github.com/Alexander272/generate_signature/backend/internal/services/signaturedata"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	templatesvc "github.com/Alexander272/generate_signature/backend/internal/services/template"
	"github.com/Alexander272/generate_signature/backend/internal/services/txmanager"
)

type Services struct {
	// dbPing — пинг пула БД для readiness-пробы; задаётся в NewServices из
	// репозитория (вне интерфейсов доменных сервисов).
	dbPing func(ctx context.Context) error

	// transaction — менеджер транзакций для сервисов, которым нужны
	// многошаговые операции в одной транзакции.
	transaction txmanager.Manager

	Builder       *builder.BuilderService
	Template      *templatesvc.Service
	SignatureData *signaturedatasvc.Service
	Storage       *storage.Service
	Generation    *generation.Service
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
	bld, err := builder.NewBuilderService()
	if err != nil {
		// Регистрация кирпичиков — статическая ошибка кода, а не
		// конфигурации: приложение с ней стартовать не должно.
		panic(fmt.Errorf("init builder service: %w", err))
	}

	uploadDir, maxSize := "./uploads", int64(10485760)
	if deps.Conf != nil {
		uploadDir = deps.Conf.FileServer.UploadDir
		maxSize = deps.Conf.FileServer.MaxSize
	}
	store, err := storage.New(uploadDir, maxSize)
	if err != nil {
		panic(fmt.Errorf("init storage service: %w", err))
	}

	templateSvc := templatesvc.New(deps.Repo.Template, bld)
	signatureDataSvc := signaturedatasvc.New(deps.Repo.SignatureData)

	return &Services{
		dbPing:        deps.Repo.Ping,
		transaction:   txmanager.New(deps.Repo.Transaction),
		Builder:       bld,
		Template:      templateSvc,
		SignatureData: signatureDataSvc,
		Storage:       store,
		Generation: generation.New(
			templateSvc,
			signatureDataSvc,
			bld,
			store,
			deps.Repo.GeneratedSignature,
		),
	}
}
