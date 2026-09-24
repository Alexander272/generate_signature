package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

type TemplateRepository interface {
	GetAll(ctx context.Context) ([]*models.TemplateListItem, error)
	GetById(ctx context.Context, id int) (*models.Template, error)
	Create(ctx context.Context, t *models.Template) (int, error)
	Update(ctx context.Context, id int, t *models.Template) error
	Delete(ctx context.Context, id int) error
}

type templateRepo struct {
	db *sql.DB
}

func NewTemplateRepository(db *sql.DB) *templateRepo {
	return &templateRepo{db: db}
}

func (r *templateRepo) GetAll(ctx context.Context) ([]*models.TemplateListItem, error) {
	query := `SELECT id, name, description, updated_at FROM templates ORDER BY created_at ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all templates. error: %w", err)
	}
	defer rows.Close()

	data := make([]*models.TemplateListItem, 0)
	for rows.Next() {
		item := &models.TemplateListItem{}
		if err := rows.Scan(&item.Id, &item.Name, &item.Description, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan template. error: %w", err)
		}
		data = append(data, item)
	}
	return data, nil
}

func (r *templateRepo) GetById(ctx context.Context, id int) (*models.Template, error) {
	query := `SELECT id, name, description, blocks, variables, created_at, updated_at FROM templates WHERE id = $1`

	t := &models.Template{}
	var rawVars []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(&t.Id, &t.Name, &t.Description, &t.Blocks, &rawVars, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("template with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to get template by id. error: %w", err)
	}
	if len(rawVars) > 0 {
		_ = json.Unmarshal(rawVars, &t.Variables)
	}
	return t, nil
}

func (r *templateRepo) Create(ctx context.Context, t *models.Template) (int, error) {
	query := `INSERT INTO templates (name, description, blocks, variables) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int
	err := r.db.QueryRowContext(ctx, query, t.Name, t.Description, string(t.Blocks), t.VariablesJSON()).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create template. error: %w", err)
	}
	return id, nil
}

func (r *templateRepo) Update(ctx context.Context, id int, t *models.Template) error {
	query := `UPDATE templates SET name = $1, description = $2, blocks = $3, variables = $4, updated_at = NOW() WHERE id = $5`

	result, err := r.db.ExecContext(ctx, query, t.Name, t.Description, string(t.Blocks), t.VariablesJSON(), id)
	if err != nil {
		return fmt.Errorf("failed to update template. error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil || rows == 0 {
		return fmt.Errorf("template with id %d not found", id)
	}
	return nil
}

func (r *templateRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM templates WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template. error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil || rows == 0 {
		return fmt.Errorf("template with id %d not found", id)
	}
	return nil
}
