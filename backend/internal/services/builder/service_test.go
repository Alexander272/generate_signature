package builder

import (
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func mustService(t *testing.T) *BuilderService {
	t.Helper()
	svc, err := NewBuilderService()
	if err != nil {
		t.Fatalf("NewBuilderService: %v", err)
	}
	return svc
}

// Реестр собирается из одного списка defaultBricks() — проверяем, что все
// кирпичики на месте, идут в нужном порядке палитры и уровни проставлены.
func TestSpecsOrderAndLevels(t *testing.T) {
	svc := mustService(t)

	var names []string
	levels := map[string]BrickLevel{}
	for _, spec := range svc.Specs() {
		names = append(names, spec.Name)
		levels[spec.Name] = spec.Level
		if spec.Level != LevelSimple && spec.Level != LevelAdvanced {
			t.Errorf("brick %s: level = %q, want simple|advanced", spec.Name, spec.Level)
		}
	}
	want := []string{"identityCard", "numberedCard", "buttonGridCard", "twoColumns", "textRow", "mutedRow", "boldRow", "kvRow", "logoRow", "bannerRow", "disclaimerRow", "spacerRow"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Errorf("specs order = %v, want %v", names, want)
	}
	for _, name := range want[:3] {
		if levels[name] != LevelSimple {
			t.Errorf("brick %s: level = %q, want simple", name, levels[name])
		}
	}
	for _, name := range want[3:] {
		if levels[name] != LevelAdvanced {
			t.Errorf("brick %s: level = %q, want advanced", name, levels[name])
		}
	}
}

func TestCompileTemplateBlocksAndRows(t *testing.T) {
	svc := mustService(t)
	ctx := models.RenderContext{
		Theme: models.DefaultTheme(),
		E:     models.EmployeeData{Email: "ivanov@sealur.ru"},
		Block: models.BlockData{Title: "Ресурсы", Items: []models.NumberedItem{{Text: "Портал", Href: "https://portal.sealur.ru"}}},
		Values: map[string]any{
			"companyName":    "ООО «Силур»",
			"companyWebsite": "https://sealur.ru",
			"companyLogoUrl": "https://sealur.ru/logo.png",
		},
	}
	blocks := []models.TemplateBlock{
		{InstanceID: "a", Brick: "identityCard", Enabled: true},
		{InstanceID: "b", Brick: "textRow", Enabled: true, Config: map[string]any{"text": "Офис <Москва>"}},
		{InstanceID: "c", Brick: "kvRow", Enabled: true, Config: map[string]any{"label": "E-Mail:", "value": "ivanov@sealur.ru", "href": "mailto:ivanov@sealur.ru"}},
		{InstanceID: "d", Brick: "numberedCard", Enabled: true},
		{InstanceID: "e", Brick: "textRow", Enabled: false, Config: map[string]any{"text": "скрыто"}},
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), blocks, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	for _, want := range []string{"ivanov@sealur.ru", "Ресурсы", "Портал", "Офис &lt;Москва&gt;"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "скрыто") {
		t.Errorf("disabled block rendered\n%s", out)
	}
}

func TestCompileTemplateUnknownBrick(t *testing.T) {
	svc := mustService(t)
	_, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{
		{InstanceID: "x", Brick: "noSuchBrick", Enabled: true},
	}, models.RenderContext{})
	if err == nil {
		t.Fatal("expected error for unknown brick, got nil")
	}
}

func TestRegisterRejectsDuplicateAndEmptyRender(t *testing.T) {
	svc := mustService(t)
	if err := svc.Register(identityCardDef()); err == nil {
		t.Error("expected duplicate registration error")
	}
	bad := BrickDefinition{Spec: BrickSpec{Name: "badRow"}}
	if err := svc.Register(bad); err == nil {
		t.Error("expected error for nil Render")
	}
}
