package models

import (
	"encoding/json"
	"time"
)

type Template struct {
	Id          int               `json:"id"`
	Name        string            `json:"name" binding:"required"`
	Description string            `json:"description"`
	Blocks      json.RawMessage   `json:"blocks" binding:"required"`
	Variables   []TemplateVariable `json:"variables"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}

// TemplateVariable — описание переменной шаблона для редактора и маппинга CSV.
type TemplateVariable struct {
	Key     string      `json:"key"`
	Label   string      `json:"label"`
	Type    string      `json:"type"` // text | email | phone | url | image | boolean | textarea | color | number | select | links
	Default interface{} `json:"default,omitempty"`
}

// variablesJSON сериализует вариант переменных в JSON-строку для записи в БД.
func (t *Template) VariablesJSON() string {
	if len(t.Variables) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(t.Variables)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

type TemplateListItem struct {
	Id          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
