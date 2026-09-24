package services

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
)

type GenerationService struct {
	generationRepo repository.GenerationRepository
	templateRepo   repository.TemplateRepository
	render         Render
}

func NewGenerationService(generationRepo repository.GenerationRepository, templateRepo repository.TemplateRepository, render Render) *GenerationService {
	return &GenerationService{
		generationRepo: generationRepo,
		templateRepo:   templateRepo,
		render:         render,
	}
}

type Generation interface {
	GetAll(ctx context.Context) ([]*models.GenerationListItem, error)
	GetById(ctx context.Context, id int) (*models.GenerationDetail, error)
	Create(ctx context.Context, dto *models.Generation) (int, error)
	Delete(ctx context.Context, id int) error
	RenderById(ctx context.Context, id int) (string, error)
}

func (s *GenerationService) GetAll(ctx context.Context) ([]*models.GenerationListItem, error) {
	return s.generationRepo.GetAll(ctx)
}

func (s *GenerationService) GetById(ctx context.Context, id int) (*models.GenerationDetail, error) {
	g, templateName, err := s.generationRepo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return &models.GenerationDetail{Generation: *g, TemplateName: templateName}, nil
}

func (s *GenerationService) Create(ctx context.Context, dto *models.Generation) (int, error) {
	// проверяем, что шаблон существует
	if _, err := s.templateRepo.GetById(ctx, dto.TemplateId); err != nil {
		return 0, err
	}
	if len(dto.Data) == 0 {
		return 0, fmt.Errorf("generation data is empty")
	}
	var rows []map[string]interface{}
	if err := json.Unmarshal(dto.Data, &rows); err != nil {
		return 0, fmt.Errorf("invalid generation data. error: %w", err)
	}
	return s.generationRepo.Create(ctx, dto)
}

func (s *GenerationService) Delete(ctx context.Context, id int) error {
	return s.generationRepo.Delete(ctx, id)
}

// RenderById генерирует подписи по сохранённому набору данных и упаковывает в ZIP.
func (s *GenerationService) RenderById(ctx context.Context, id int) (string, error) {
	g, _, err := s.generationRepo.GetById(ctx, id)
	if err != nil {
		return "", err
	}

	t, err := s.templateRepo.GetById(ctx, g.TemplateId)
	if err != nil {
		return "", err
	}

	var rows []map[string]interface{}
	if err := json.Unmarshal(g.Data, &rows); err != nil {
		return "", fmt.Errorf("invalid generation data. error: %w", err)
	}

	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		body, err := s.render.RenderBlocks(ctx, t.Blocks, row)
		if err != nil {
			return "", err
		}

		name := "signature"
		if email, ok := row["email"].(string); ok && email != "" {
			name = strings.SplitN(email, "@", 2)[0]
		} else if fn, ok := row["name"].(string); ok && fn != "" {
			name = fn
		}

		zipFile, err := zipWriter.Create(name + ".html")
		if err != nil {
			return "", fmt.Errorf("failed to create zip entry. error: %w", err)
		}
		if _, err := zipFile.Write([]byte(body)); err != nil {
			return "", fmt.Errorf("failed to write zip entry. error: %w", err)
		}
	}

	if err := zipWriter.Close(); err != nil {
		return "", fmt.Errorf("failed to close zip. error: %w", err)
	}

	return buf.String(), nil
}

func (s *GenerationService) fileName() string {
	return fmt.Sprintf("Подписи-%s.zip", time.Now().Format("2006-01-02"))
}