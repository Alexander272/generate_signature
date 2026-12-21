package repository

import (
	"github.com/Alexander272/generate_signature/backend/internal/config"
	"github.com/Alexander272/generate_signature/backend/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Tx — транзакция БД. Алиас, а не отдельный интерфейс: реализация транзакции
// живёт в postgres, а сервисы знают только узкий срез repository.Tx — иначе
// каждый файл сервисов тянет в импорты конкретный драйвер.
type Tx = postgres.Tx

type Transaction interface {
	postgres.Transaction
}

type Repository struct {
	Transaction
	Template           postgres.Template
	SignatureData      postgres.SignatureData
	GeneratedSignature postgres.GeneratedSignature
}

func NewRepository(pool *pgxpool.Pool, conf config.AuthConfig) *Repository {
	transaction := postgres.NewTransactionRepo(pool)

	return &Repository{
		Transaction:        transaction,
		Template:           postgres.NewTemplateRepo(pool, transaction),
		SignatureData:      postgres.NewSignatureDataRepo(pool, transaction),
		GeneratedSignature: postgres.NewGeneratedSignatureRepo(pool, transaction),
	}
}
