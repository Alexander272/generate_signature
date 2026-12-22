// Package template — сервис сохранения шаблонов подписей: CRUD поверх
// репозитория с валидацией дерева блоков через builder перед записью.
package template

import (
	"context"
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/google/uuid"
)

// Repository — узкий срез репозитория, нужный сервису (реализуется
// postgres.Template).
type Repository interface {
	Create(ctx context.Context, tpl *models.Template) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error)
	List(ctx context.Context, activeOnly bool) ([]models.Template, error)
	Update(ctx context.Context, tpl *models.Template) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo    Repository
	builder *builder.BuilderService
}

func New(repo Repository, bld *builder.BuilderService) *Service {
	return &Service{repo: repo, builder: bld}
}

func (s *Service) Create(ctx context.Context, tpl *models.Template) error {
	if err := s.validate(tpl); err != nil {
		return err
	}
	return s.repo.Create(ctx, tpl)
}

func (s *Service) Update(ctx context.Context, tpl *models.Template) error {
	if err := s.validate(tpl); err != nil {
		return err
	}
	return s.repo.Update(ctx, tpl)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*models.Template, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, activeOnly bool) ([]models.Template, error) {
	return s.repo.List(ctx, activeOnly)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) validate(tpl *models.Template) error {
	// Название нормализуем до записи: уникальность в БД считается без
	// учёта регистра, а пробелы по краям только создавали бы «разные» имена.
	tpl.Name = strings.TrimSpace(tpl.Name)
	if tpl.Name == "" {
		return fmt.Errorf("template: пустое название")
	}
	// Общие значения: nil -> пустая карта; пустые строки выбрасываем —
	// пустое значение значит «нет общего значения», а не «перекрыть в ноль»
	// (семантика builder.MergeValues на чтении).
	if tpl.DefaultValues == nil {
		tpl.DefaultValues = map[string]any{}
	}
	for k, v := range tpl.DefaultValues {
		if s, ok := v.(string); ok {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				tpl.DefaultValues[k] = trimmed
			} else {
				delete(tpl.DefaultValues, k)
			}
		} else if v == nil {
			delete(tpl.DefaultValues, k)
		}
	}
	if s.builder != nil {
		if err := s.builder.ValidateTemplate(tpl.Blocks); err != nil {
			return fmt.Errorf("template: %w", err)
		}
	}
	return nil
}
