package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

type GenerationRepository interface {
	GetAll(ctx context.Context) ([]*models.GenerationListItem, error)
	GetById(ctx context.Context, id int) (*models.Generation, string, error) // + имя шаблона
	Create(ctx context.Context, g *models.Generation) (int, error)
	Delete(ctx context.Context, id int) error
}

type generationRepo struct {
	db *sql.DB
}

func NewGenerationRepository(db *sql.DB) *generationRepo {
	return &generationRepo{db: db}
}

func (r *generationRepo) GetAll(ctx context.Context) ([]*models.GenerationListItem, error) {
	query := `SELECT g.id, g.template_id, t.name, g.name,
		jsonb_array_length(g.data), g.created_at, g.updated_at
		FROM generations g
		JOIN templates t ON t.id = g.template_id
		ORDER BY g.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all generations. error: %w", err)
	}
	defer rows.Close()

	data := make([]*models.GenerationListItem, 0)
	for rows.Next() {
		item := &models.GenerationListItem{}
		var createdAt time.Time
		if err := rows.Scan(&item.Id, &item.TemplateId, &item.TemplateName, &item.Name, &item.RowsCount, &createdAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan generation. error: %w", err)
		}
		item.CreatedAt = createdAt
		data = append(data, item)
	}
	return data, nil
}

func (r *generationRepo) GetById(ctx context.Context, id int) (*models.Generation, string, error) {
	query := `SELECT g.id, g.template_id, t.name, g.name, g.headers, g.data, g.created_at, g.updated_at
		FROM generations g
		JOIN templates t ON t.id = g.template_id
		WHERE g.id = $1`

	g := &models.Generation{}
	var templateName string
	var rawHeaders, rawData []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(&g.Id, &g.TemplateId, &templateName, &g.Name, &rawHeaders, &rawData, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", fmt.Errorf("generation with id %d not found", id)
		}
		return nil, "", fmt.Errorf("failed to get generation by id. error: %w", err)
	}
	if len(rawHeaders) > 0 {
		_ = json.Unmarshal(rawHeaders, &g.Headers)
	}
	g.Data = rawData
	return g, templateName, nil
}

func (r *generationRepo) Create(ctx context.Context, g *models.Generation) (int, error) {
	query := `INSERT INTO generations (template_id, name, headers, data) VALUES ($1, $2, $3, $4) RETURNING id`

	var id int
	err := r.db.QueryRowContext(ctx, query, g.TemplateId, g.Name, generationHeadersJSON(g), string(g.Data)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create generation. error: %w", err)
	}
	return id, nil
}

func (r *generationRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM generations WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete generation. error: %w", err)
	}
	if rows, err := result.RowsAffected(); err != nil || rows == 0 {
		return fmt.Errorf("generation with id %d not found", id)
	}
	return nil
}

// generationHeadersJSON сериализует заголовки в JSON-строку для записи в БД.
func generationHeadersJSON(g *models.Generation) string {
	if len(g.Headers) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(g.Headers)
	if err != nil {
		return "[]"
	}
	return string(raw)
}