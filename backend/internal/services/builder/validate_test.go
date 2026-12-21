package builder

import (
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func TestValidateTemplate(t *testing.T) {
	svc := mustService(t)

	valid := []models.TemplateBlock{
		{InstanceID: "a", Brick: "identityCard", Enabled: true},
		{
			InstanceID: "c", Brick: "twoColumns", Enabled: true,
			Columns: [][]models.TemplateBlock{
				{{InstanceID: "b", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "x"}}},
			},
		},
	}
	if err := svc.ValidateTemplate(valid); err != nil {
		t.Errorf("valid template rejected: %v", err)
	}

	cases := map[string][]models.TemplateBlock{
		"unknown brick": {
			{InstanceID: "a", Brick: "noSuchBrick", Enabled: true},
		},
		"unknown nested brick": {
			{InstanceID: "c", Brick: "twoColumns", Enabled: true, Columns: [][]models.TemplateBlock{
				{{InstanceID: "b", Brick: "noSuchBrick", Enabled: true}},
			}},
		},
		"duplicate instanceId": {
			{InstanceID: "a", Brick: "textRow", Enabled: true},
			{InstanceID: "a", Brick: "textRow", Enabled: true},
		},
		"duplicate instanceId nested": {
			{InstanceID: "a", Brick: "twoColumns", Enabled: true, Columns: [][]models.TemplateBlock{
				{{InstanceID: "a", Brick: "textRow", Enabled: true}},
			}},
		},
		"columns on row brick": {
			{InstanceID: "a", Brick: "textRow", Enabled: true, Columns: [][]models.TemplateBlock{
				{{InstanceID: "b", Brick: "textRow", Enabled: true}},
			}},
		},
	}
	for name, blocks := range cases {
		if err := svc.ValidateTemplate(blocks); err == nil {
			t.Errorf("%s: expected validation error, got nil", name)
		}
	}
}
