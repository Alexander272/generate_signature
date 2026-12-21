package postgres

import (
	"context"
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type generatedSignatureRepo struct {
	db *pgxpool.Pool
	Transaction
}

func NewGeneratedSignatureRepo(db *pgxpool.Pool, tr Transaction) *generatedSignatureRepo {
	return &generatedSignatureRepo{
		db:          db,
		Transaction: tr,
	}
}

// GeneratedSignature — реестр сгенерированных подписей (метаданные файлов
// в storage).
type GeneratedSignature interface {
	// Upsert вставляет запись или обновляет существующую по ключу
	// (перегенерация того же ключа).
	Upsert(ctx context.Context, gen *models.GeneratedSignature) error
	GetByKey(ctx context.Context, key string) (*models.GeneratedSignature, error)
	// List возвращает записи; templateID != nil — только по этому шаблону.
	List(ctx context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error)
	DeleteByKey(ctx context.Context, key string) error
}

const generatedSignatureColumns = `id, template_id, signature_data_id, key, created_at, updated_at`

func scanGeneratedSignature(row interface {
	Scan(dest ...any) error
}) (*models.GeneratedSignature, error) {
	gen := &models.GeneratedSignature{}
	if err := row.Scan(&gen.ID, &gen.TemplateID, &gen.SignatureDataID, &gen.Key, &gen.CreatedAt, &gen.UpdatedAt); err != nil {
		return nil, err
	}
	return gen, nil
}

func (r *generatedSignatureRepo) Upsert(ctx context.Context, gen *models.GeneratedSignature) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO generated_signatures (template_id, signature_data_id, key) VALUES ($1, $2, $3)
		 ON CONFLICT (key) DO UPDATE
		   SET template_id = EXCLUDED.template_id,
		       signature_data_id = EXCLUDED.signature_data_id
		 RETURNING id, created_at, updated_at`,
		gen.TemplateID, gen.SignatureDataID, gen.Key,
	).Scan(&gen.ID, &gen.CreatedAt, &gen.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert generated signature: %w", err)
	}
	return nil
}

func (r *generatedSignatureRepo) GetByKey(ctx context.Context, key string) (*models.GeneratedSignature, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+generatedSignatureColumns+` FROM generated_signatures WHERE key = $1`, key)
	gen, err := scanGeneratedSignature(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("generated signature %q: %w", key, err)
		}
		return nil, fmt.Errorf("get generated signature: %w", err)
	}
	return gen, nil
}

func (r *generatedSignatureRepo) List(ctx context.Context, templateID *uuid.UUID) ([]models.GeneratedSignature, error) {
	query := `SELECT ` + generatedSignatureColumns + ` FROM generated_signatures`
	args := []any{}
	if templateID != nil {
		query += ` WHERE template_id = $1`
		args = append(args, *templateID)
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list generated signatures: %w", err)
	}
	defer rows.Close()

	var out []models.GeneratedSignature
	for rows.Next() {
		gen, err := scanGeneratedSignature(rows)
		if err != nil {
			return nil, fmt.Errorf("list generated signatures: %w", err)
		}
		out = append(out, *gen)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list generated signatures: %w", err)
	}
	return out, nil
}

func (r *generatedSignatureRepo) DeleteByKey(ctx context.Context, key string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM generated_signatures WHERE key = $1`, key)
	if err != nil {
		return fmt.Errorf("delete generated signature: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("generated signature %q: %w", key, pgx.ErrNoRows)
	}
	return nil
}
