package models

import (
	"encoding/json"
	"time"
)

// Generation — сохранённый набор данных для массовой генерации подписей
// (массив строк-значений переменных шаблона). Позволяет перегенерировать
// подписи позже без повторного ввода таблицы.
type Generation struct {
	Id         int             `json:"id"`
	TemplateId int             `json:"templateId" binding:"required"`
	Name       string          `json:"name"`
	Headers    []string        `json:"headers"`
	Data       json.RawMessage `json:"data" binding:"required"` // массив строк: [{key: value, ...}]
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

type GenerationListItem struct {
	Id           int       `json:"id"`
	TemplateId   int       `json:"templateId"`
	TemplateName string    `json:"templateName"`
	Name         string    `json:"name"`
	RowsCount    int       `json:"rowsCount"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type GenerationDetail struct {
	Generation
	TemplateName string `json:"templateName"`
}