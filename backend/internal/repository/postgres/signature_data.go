package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type signatureDataRepo struct {
	db *pgxpool.Pool
	Transaction
}

func NewSignatureDataRepo(db *pgxpool.Pool, tr Transaction) *signatureDataRepo {
	return &signatureDataRepo{
		db:          db,
		Transaction: tr,
	}
}

// SignatureData — хранение заполненных наборов значений полей подписи.
type SignatureData interface {
	Create(ctx context.Context, data *models.SignatureData) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.SignatureData, error)
	List(ctx context.Context, templateID *uuid.UUID) ([]models.SignatureData, error)
	Update(ctx context.Context, data *models.SignatureData) error
	Delete(ctx context.Context, id uuid.UUID) error
}

const signatureDataColumns = `id, template_id, name, values, created_at, updated_at`

func marshalValues(values map[string]any) ([]byte, error) {
	if values == nil {
		values = map[string]any{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("marshal signature data values: %w", err)
	}
	return raw, nil
}

func scanSignatureData(row interface {
	Scan(dest ...any) error
}) (*models.SignatureData, error) {
	data := &models.SignatureData{}
	var raw []byte
	if err := row.Scan(&data.ID, &data.TemplateID, &data.Name, &raw, &data.CreatedAt, &data.UpdatedAt); err != nil {
		return nil, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &data.Values); err != nil {
			return nil, fmt.Errorf("unmarshal signature data values: %w", err)
		}
	}
	if data.Values == nil {
		data.Values = map[string]any{}
	}
	return data, nil
}

func (r *signatureDataRepo) Create(ctx context.Context, data *models.SignatureData) error {
	raw, err := marshalValues(data.Values)
	if err != nil {
		return err
	}
	err = r.db.QueryRow(ctx,
		`INSERT INTO signature_data (template_id, name, values) VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		data.TemplateID, data.Name, raw,
	).Scan(&data.ID, &data.CreatedAt, &data.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create signature data: %w", err)
	}
	return nil
}

func (r *signatureDataRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.SignatureData, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+signatureDataColumns+` FROM signature_data WHERE id = $1`, id)
	data, err := scanSignatureData(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("signature data %s: %w", id, err)
		}
		return nil, fmt.Errorf("get signature data: %w", err)
	}
	return data, nil
}

// List возвращает сохранённые наборы; при templateID != nil — только
// привязанные к этому шаблону.
func (r *signatureDataRepo) List(ctx context.Context, templateID *uuid.UUID) ([]models.SignatureData, error) {
	query := `SELECT ` + signatureDataColumns + ` FROM signature_data`
	args := []any{}
	if templateID != nil {
		query += ` WHERE template_id = $1`
		args = append(args, *templateID)
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list signature data: %w", err)
	}
	defer rows.Close()

	var out []models.SignatureData
	for rows.Next() {
		data, err := scanSignatureData(rows)
		if err != nil {
			return nil, fmt.Errorf("list signature data: %w", err)
		}
		out = append(out, *data)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list signature data: %w", err)
	}
	return out, nil
}

func (r *signatureDataRepo) Update(ctx context.Context, data *models.SignatureData) error {
	raw, err := marshalValues(data.Values)
	if err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE signature_data SET template_id = $1, name = $2, values = $3 WHERE id = $4`,
		data.TemplateID, data.Name, raw, data.ID)
	if err != nil {
		return fmt.Errorf("update signature data: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("signature data %s not found", data.ID)
	}
	return nil
}

func (r *signatureDataRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM signature_data WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete signature data: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("signature data %s not found", id)
	}
	return nil
}
