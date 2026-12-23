package utils

import (
	"errors"
	"os"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/Alexander272/generate_signature/backend/internal/models/response"
	"github.com/Alexander272/generate_signature/backend/internal/services/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var errEmptyName = errors.New("пустое название")

// SendError отправляет ошибку доменным путём: отсутствующая запись и
// отсутствующий файл — 404, некорректный ключ хранилища — 400, дубликат
// названия шаблона — 409, остальное разбирает response.SendError
// (доменные ошибки с кодом, валидация, 500).
func SendError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrSignatureTemplateNameExists):
		response.SendError(c, models.ErrSignatureTemplateNameExists)
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, os.ErrNotExist):
		response.SendError(c, models.ErrNoRows)
	case errors.Is(err, storage.ErrInvalidKey):
		SendFieldError(c, "key", err)
	default:
		response.SendError(c, err)
	}
}

// SendFieldError — клиентская ошибка по конкретному полю запроса.
func SendFieldError(c *gin.Context, field string, err error) {
	response.SendError(c, &response.InputFieldError{Field: field, Err: err})
}

// RequireName проверяет название ресурса: пустое (после обрезки) — 400.
func RequireName(c *gin.Context, name string) bool {
	if name == "" {
		SendFieldError(c, "name", errEmptyName)
		return false
	}
	return true
}

// RequireQuery читает обязательный query-параметр, обрезая пробелы по
// краям: пустое значение — 400 с ошибкой по этому полю.
func RequireQuery(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Query(name))
	if value == "" {
		SendFieldError(c, name, models.ErrRequiredQueryParam)
		return "", false
	}
	return value, true
}

// ParseUUID разбирает uuid из параметра роута; при ошибке шлёт 400 и
// возвращает ok=false.
func ParseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		SendFieldError(c, param, err)
		return uuid.Nil, false
	}
	return id, true
}
