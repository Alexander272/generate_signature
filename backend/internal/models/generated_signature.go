package models

import (
	"time"

	"github.com/google/uuid"
)

// GeneratedSignature — запись реестра сгенерированных подписей: какой файл
// (Key в storage) каким шаблоном и из каких данных получен. Позволяет
// перечислять сгенерированное, перегенерировать пачку после правки шаблона
// и находить подпись сотрудника, не зная его ключа наизусть.
type GeneratedSignature struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	TemplateID      uuid.UUID  `json:"templateId" db:"template_id"`
	SignatureDataID *uuid.UUID `json:"signatureDataId,omitempty" db:"signature_data_id"`
	Key             string     `json:"key" db:"key"`
	CreatedAt       time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time  `json:"updatedAt" db:"updated_at"`
}
