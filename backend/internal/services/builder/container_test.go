package builder

import (
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func fullCtx() models.RenderContext {
	return models.RenderContext{
		Theme: models.DefaultTheme(),
		E:     models.EmployeeData{Email: "ivanov@sealur.ru"},
		Block: models.BlockData{Title: "Иван Иванов"},
		Values: map[string]any{
			"companyName":    "ООО «Силур»",
			"companyWebsite": "https://sealur.ru",
			"companyLogoUrl": "https://sealur.ru/logo.png",
		},
	}
}

// Пресет identityCard рендерится развёрнутым деревом — результат обязан
// совпадать с рендером самого развёрнутого дерева (то, что выдаёт Ungroup).
func TestIdentityCardEqualsUngrouped(t *testing.T) {
	svc := mustService(t)
	ctx := fullCtx()

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config:     map[string]any{"greeting": "С уважением,", "logoWidth": 150},
	}

	viaPreset, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{preset}, ctx)
	if err != nil {
		t.Fatalf("preset render: %v", err)
	}

	tree, err := svc.Ungroup(preset)
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	if tree.Brick != "twoColumns" {
		t.Fatalf("ungrouped brick = %q, want twoColumns", tree.Brick)
	}
	if len(tree.Columns) != 2 || len(tree.Columns[0]) != 1 || len(tree.Columns[1]) != 5 {
		t.Fatalf("ungrouped columns = %+v, want [1, 5]", tree.Columns)
	}
	if tree.InstanceID != preset.InstanceID {
		t.Errorf("ungrouped InstanceID = %q, want %q", tree.InstanceID, preset.InstanceID)
	}

	viaTree, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{tree}, ctx)
	if err != nil {
		t.Fatalf("tree render: %v", err)
	}

	if viaPreset != viaTree {
		t.Errorf("preset and ungrouped renders differ:\npreset:\n%s\ntree:\n%s", viaPreset, viaTree)
	}
	for _, want := range []string{"ivanov@sealur.ru", "Иван Иванов", "ООО «Силур»", "https://sealur.ru"} {
		if !strings.Contains(viaTree, want) {
			t.Errorf("ungrouped render does not contain %q\n%s", want, viaTree)
		}
	}
}

func TestUngroupRejectsNonPreset(t *testing.T) {
	svc := mustService(t)
	if _, err := svc.Ungroup(models.TemplateBlock{Brick: "numberedCard", Enabled: true}); err == nil {
		t.Error("expected error ungrouping numberedCard")
	}
}

// Пустая левая колонка (нет логотипа) не должна оставлять ячейку с разделителем.
func TestTwoColumnsSkipsEmptyColumn(t *testing.T) {
	svc := mustService(t)
	ctx := fullCtx()
	ctx.Values["companyLogoUrl"] = ""

	blk := models.TemplateBlock{
		InstanceID: "c1",
		Brick:      "twoColumns",
		Enabled:    true,
		Config:     map[string]any{"divider": true},
		Columns: [][]models.TemplateBlock{
			{{InstanceID: "logo", Brick: "logoRow", Enabled: true, Config: map[string]any{"src": ".Company.LogoURL", "alt": "лого", "width": 140}}},
			{{InstanceID: "mail", Brick: "kvRow", Enabled: true, Config: map[string]any{"label": "E-Mail:", "value": ".E.Email", "href": "mailto:.E.Email"}}},
		},
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{blk}, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	if !strings.Contains(out, "ivanov@sealur.ru") {
		t.Errorf("output should contain email\n%s", out)
	}
	if strings.Count(out, "border-right:3px solid") != 0 {
		t.Errorf("single remaining column must not render divider cell\n%s", out)
	}
}

// Тема контейнера каскадируется в дочерние строки, тема строки перекрывает её.
func TestContainerThemeCascade(t *testing.T) {
	svc := mustService(t)
	ctx := fullCtx()

	accent := "#ff0000"
	link := "#00ff00"
	blk := models.TemplateBlock{
		InstanceID: "c1",
		Brick:      "twoColumns",
		Enabled:    true,
		Theme:      models.BlockTheme{AccentColor: &accent},
		Columns: [][]models.TemplateBlock{
			{
				{InstanceID: "b1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "из контейнера"}},
				{InstanceID: "b2", Brick: "boldRow", Enabled: true, Theme: models.BlockTheme{AccentColor: &link}, Config: map[string]any{"text": "своя тема"}},
			},
		},
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{blk}, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	if !strings.Contains(out, "color:"+accent) {
		t.Errorf("container theme did not cascade to child\n%s", out)
	}
	if !strings.Contains(out, "color:"+link) {
		t.Errorf("child theme did not override container theme\n%s", out)
	}
}
