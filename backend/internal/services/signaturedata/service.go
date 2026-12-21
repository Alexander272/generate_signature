// Package signaturedata — сервис сохранённых наборов значений полей
// подписи: CRUD поверх репозитория с нормализацией перед записью.
// Значения, сохранённые здесь, подставляются в шаблон при следующих
// генерациях, чтобы не заполнять одно и то же каждый раз.
package signaturedata

import (
	"context"
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/google/uuid"
)

// Repository — узкий срез репозитория, нужный сервису (реализуется
// postgres.SignatureData).
type Repository interface {
	Create(ctx context.Context, data *models.SignatureData) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.SignatureData, error)
	List(ctx context.Context, templateID *uuid.UUID) ([]models.SignatureData, error)
	Update(ctx context.Context, data *models.SignatureData) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, data *models.SignatureData) error {
	if err := s.normalize(data); err != nil {
		return err
	}
	return s.repo.Create(ctx, data)
}

func (s *Service) Update(ctx context.Context, data *models.SignatureData) error {
	if err := s.normalize(data); err != nil {
		return err
	}
	return s.repo.Update(ctx, data)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*models.SignatureData, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, templateID *uuid.UUID) ([]models.SignatureData, error) {
	return s.repo.List(ctx, templateID)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) normalize(data *models.SignatureData) error {
	data.Name = strings.TrimSpace(data.Name)
	if data.Name == "" {
		return fmt.Errorf("signature data: пустое название")
	}
	if data.Values == nil {
		data.Values = map[string]any{}
	}
	return nil
}
