package postgres

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestTemplateWriteErrUniqueViolation(t *testing.T) {
	unique := fmt.Errorf("dup: %w", &pgconn.PgError{Code: "23505", Message: "duplicate key"})
	err := templateWriteErr("create template", unique)
	if !errors.Is(err, models.ErrSignatureTemplateNameExists) {
		t.Errorf("expected ErrSignatureTemplateNameExists, got %v", err)
	}

	other := templateWriteErr("create template", &pgconn.PgError{Code: "23503"})
	if errors.Is(other, models.ErrSignatureTemplateNameExists) {
		t.Errorf("non-unique pg error must not map to name-exists, got %v", other)
	}
}
