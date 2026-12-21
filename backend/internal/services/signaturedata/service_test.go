package signaturedata

import (
	"context"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/google/uuid"
)

type fakeRepo struct{ created bool }

func (f *fakeRepo) Create(_ context.Context, d *models.SignatureData) error {
	f.created = true
	d.ID = uuid.New()
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, _ uuid.UUID) (*models.SignatureData, error) {
	return &models.SignatureData{}, nil
}
func (f *fakeRepo) List(_ context.Context, _ *uuid.UUID) ([]models.SignatureData, error) {
	return nil, nil
}
func (f *fakeRepo) Update(_ context.Context, _ *models.SignatureData) error { return nil }
func (f *fakeRepo) Delete(_ context.Context, _ uuid.UUID) error             { return nil }

func TestCreateNormalizesBeforeSave(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo)
	ctx := context.Background()

	if err := svc.Create(ctx, &models.SignatureData{Name: "  "}); err == nil {
		t.Error("expected error for empty name")
	}
	if repo.created {
		t.Fatal("repo must not be called for invalid data")
	}

	// Название обрезается, nil Values превращается в пустую карту.
	data := &models.SignatureData{Name: "  Иванов  "}
	if err := svc.Create(ctx, data); err != nil {
		t.Fatalf("create: %v", err)
	}
	if data.Name != "Иванов" {
		t.Errorf("name not trimmed: %q", data.Name)
	}
	if data.Values == nil {
		t.Error("nil Values not normalized to empty map")
	}
	if !repo.created {
		t.Error("repo.Create not called")
	}
}
