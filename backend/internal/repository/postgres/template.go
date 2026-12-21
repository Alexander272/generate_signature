package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// templateWriteErr превращает нарушение уникальности названия (23505)
// в доменную ошибку, остальные — в обычный врап с операцией.
func templateWriteErr(op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%s: %w: %w", op, models.ErrSignatureTemplateNameExists, err)
	}
	return fmt.Errorf("%s: %w", op, err)
}

type templateRepo struct {
	db *pgxpool.Pool
	Transaction
}

func NewTemplateRepo(db *pgxpool.Pool, tr Transaction) *templateRepo {
	return &templateRepo{
		db:          db,
		Transaction: tr,
	}
}

// Template — хранение шаблонов подписей (блоки — JSONB).
type Template interface {
	Create(ctx context.Context, tpl *models.Template) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error)
	List(ctx context.Context, activeOnly bool) ([]models.Template, error)
	Update(ctx context.Context, tpl *models.Template) error
	Delete(ctx context.Context, id uuid.UUID) error
}

const templateColumns = `id, name, description, blocks, is_active, created_at, updated_at`

func marshalBlocks(blocks []models.TemplateBlock) ([]byte, error) {
	if blocks == nil {
		blocks = []models.TemplateBlock{}
	}
	raw, err := json.Marshal(blocks)
	if err != nil {
		return nil, fmt.Errorf("marshal template blocks: %w", err)
	}
	return raw, nil
}

func scanTemplate(row interface {
	Scan(dest ...any) error
}) (*models.Template, error) {
	tpl := &models.Template{}
	var raw []byte
	if err := row.Scan(&tpl.ID, &tpl.Name, &tpl.Description, &raw, &tpl.IsActive, &tpl.CreatedAt, &tpl.UpdatedAt); err != nil {
		return nil, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &tpl.Blocks); err != nil {
			return nil, fmt.Errorf("unmarshal template blocks: %w", err)
		}
	}
	if tpl.Blocks == nil {
		tpl.Blocks = []models.TemplateBlock{}
	}
	return tpl, nil
}

func (r *templateRepo) Create(ctx context.Context, tpl *models.Template) error {
	raw, err := marshalBlocks(tpl.Blocks)
	if err != nil {
		return err
	}
	err = r.db.QueryRow(ctx,
		`INSERT INTO signature_templates (name, description, blocks, is_active) VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at, updated_at`,
		tpl.Name, tpl.Description, raw, tpl.IsActive,
	).Scan(&tpl.ID, &tpl.CreatedAt, &tpl.UpdatedAt)
	if err != nil {
		return templateWriteErr("create template", err)
	}
	return nil
}

func (r *templateRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	row := r.db.QueryRow(ctx,
		`SELECT `+templateColumns+` FROM signature_templates WHERE id = $1`, id)
	tpl, err := scanTemplate(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("template %s: %w", id, err)
		}
		return nil, fmt.Errorf("get template: %w", err)
	}
	return tpl, nil
}

// List возвращает шаблоны, новые сверху; activeOnly ограничивает выборку
// активными.
func (r *templateRepo) List(ctx context.Context, activeOnly bool) ([]models.Template, error) {
	query := `SELECT ` + templateColumns + ` FROM signature_templates`
	args := []any{}
	if activeOnly {
		query += ` WHERE is_active = $1`
		args = append(args, true)
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	defer rows.Close()

	var out []models.Template
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("list templates: %w", err)
		}
		out = append(out, *tpl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	return out, nil
}

func (r *templateRepo) Update(ctx context.Context, tpl *models.Template) error {
	raw, err := marshalBlocks(tpl.Blocks)
	if err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE signature_templates SET name = $1, description = $2, blocks = $3, is_active = $4 WHERE id = $5`,
		tpl.Name, tpl.Description, raw, tpl.IsActive, tpl.ID)
	if err != nil {
		return templateWriteErr("update template", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("template %s not found", tpl.ID)
	}
	return nil
}

func (r *templateRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM signature_templates WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("template %s not found", id)
	}
	return nil
}
