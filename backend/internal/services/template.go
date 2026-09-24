package services

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/repository"
)

type TemplateService struct {
	repo   repository.TemplateRepository
	render Render
}

func NewTemplateService(repo repository.TemplateRepository, render Render) *TemplateService {
	return &TemplateService{repo: repo, render: render}
}

type Template interface {
	GetAll(ctx context.Context) ([]*models.TemplateListItem, error)
	GetById(ctx context.Context, id int) (*models.Template, error)
	Create(ctx context.Context, dto *models.Template) (int, error)
	Update(ctx context.Context, id int, dto *models.Template) error
	Delete(ctx context.Context, id int) error
	RenderById(ctx context.Context, id int, values map[string]interface{}) (string, error)
	RenderBlocks(ctx context.Context, raw json.RawMessage, values map[string]interface{}) (string, error)
	RenderCSV(ctx context.Context, templateId int, reader *bytes.Buffer, mapping []models.CSVMapping) (string, error)
}

func (s *TemplateService) GetAll(ctx context.Context) ([]*models.TemplateListItem, error) {
	return s.repo.GetAll(ctx)
}

func (s *TemplateService) GetById(ctx context.Context, id int) (*models.Template, error) {
	return s.repo.GetById(ctx, id)
}

func (s *TemplateService) Create(ctx context.Context, dto *models.Template) (int, error) {
	if err := s.validateBlocks(dto.Blocks); err != nil {
		return 0, err
	}
	return s.repo.Create(ctx, dto)
}

func (s *TemplateService) Update(ctx context.Context, id int, dto *models.Template) error {
	if err := s.validateBlocks(dto.Blocks); err != nil {
		return err
	}
	dto.Id = id
	return s.repo.Update(ctx, id, dto)
}

func (s *TemplateService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *TemplateService) RenderById(ctx context.Context, id int, values map[string]interface{}) (string, error) {
	t, err := s.repo.GetById(ctx, id)
	if err != nil {
		return "", err
	}
	return s.RenderBlocks(ctx, t.Blocks, values)
}

func (s *TemplateService) RenderBlocks(ctx context.Context, raw json.RawMessage, values map[string]interface{}) (string, error) {
	if s.render == nil {
		return "", fmt.Errorf("render service is not initialized")
	}
	return s.render.RenderBlocks(ctx, raw, values)
}

// RenderCSV генерирует подписи для каждой строки CSV по шаблону и упаковывает в ZIP.
// mapping: колонки CSV -> переменные.
func (s *TemplateService) RenderCSV(ctx context.Context, templateId int, reader *bytes.Buffer, mapping []models.CSVMapping) (string, error) {
	t, err := s.repo.GetById(ctx, templateId)
	if err != nil {
		return "", err
	}

	rows, err := ParseCSVRows(reader, mapping)
	if err != nil {
		return "", err
	}

	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	for _, row := range rows {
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

func (s *TemplateService) validateBlocks(raw json.RawMessage) error {
	var structure models.Structure
	if err := json.Unmarshal(raw, &structure); err != nil {
		return fmt.Errorf("invalid structure json. error: %w", err)
	}
	return nil
}