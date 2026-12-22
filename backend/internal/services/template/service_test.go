package template

import (
	"context"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/services/builder"
	"github.com/google/uuid"
)

// fakeRepo записывает, что сервис реально дошёл до репозитория.
type fakeRepo struct {
	created bool
	updated bool
}

func (f *fakeRepo) Create(_ context.Context, tpl *models.Template) error {
	f.created = true
	tpl.ID = uuid.New()
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, _ uuid.UUID) (*models.Template, error) {
	return &models.Template{}, nil
}
func (f *fakeRepo) List(_ context.Context, _ bool) ([]models.Template, error) {
	return nil, nil
}
func (f *fakeRepo) Update(_ context.Context, _ *models.Template) error {
	f.updated = true
	return nil
}
func (f *fakeRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func newTestService(repo Repository) *Service {
	bld, err := builder.NewBuilderService()
	if err != nil {
		panic(err)
	}
	return New(repo, bld)
}

func TestCreateValidatesBeforeSave(t *testing.T) {
	repo := &fakeRepo{}
	svc := newTestService(repo)
	ctx := context.Background()

	// Пустое название — отказ до репозитория.
	if err := svc.Create(ctx, &models.Template{Name: " "}); err == nil {
		t.Error("expected error for empty name")
	}
	// Неизвестный кирпичик — отказ до репозитория.
	bad := &models.Template{Name: "Шаблон", Blocks: []models.TemplateBlock{
		{InstanceID: "1", Brick: "noSuchBrick", Enabled: true},
	}}
	if err := svc.Create(ctx, bad); err == nil {
		t.Error("expected error for unknown brick")
	}
	if repo.created {
		t.Fatal("repo.Create must not be called for invalid templates")
	}

	// Валидный шаблон доходит до репозитория и получает ID; название
	// по краям обрезается до записи.
	good := &models.Template{Name: "  Шаблон  ", IsActive: true, Blocks: []models.TemplateBlock{
		{InstanceID: "1", Brick: "identityCard", Enabled: true},
	}, DefaultValues: map[string]any{
		"companyName":    "  ООО «Силур»  ",
		"companyWebsite": "",
		"companyLogoUrl": nil,
	}}
	if err := svc.Create(ctx, good); err != nil {
		t.Fatalf("create valid template: %v", err)
	}
	if good.Name != "Шаблон" {
		t.Errorf("name not trimmed before save: %q", good.Name)
	}
	// Общие значения нормализованы: строки обрезаны, пустые выброшены.
	if len(good.DefaultValues) != 1 || good.DefaultValues["companyName"] != "ООО «Силур»" {
		t.Errorf("defaultValues not normalized: %+v", good.DefaultValues)
	}
	if !repo.created || good.ID == uuid.Nil {
		t.Errorf("repo.Create not called or ID not set (created=%v id=%v)", repo.created, good.ID)
	}

	// Update валидирует так же.
	good.Name = "Переименованный"
	if err := svc.Update(ctx, good); err != nil {
		t.Fatalf("update valid template: %v", err)
	}
	if !repo.updated {
		t.Error("repo.Update not called")
	}
}
