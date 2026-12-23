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
	want := []string{"identityCard", "numberedCard", "buttonGridCard", "twoColumns", "textRow", "mutedRow", "boldRow", "kvRow", "bannerRow", "disclaimerRow", "spacerRow"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Errorf("specs order = %v, want %v", names, want)
	}
	// LevelSimple — то, что доступно обычному пользователю без конструктора:
	// готовые карточки + самостоятельные контентные блоки (дисклеймер,
	// картинки), которые добавляют целиком. Остальные — кирпичики
	// конструктора (текст, колонки, отступ).
	simple := map[string]bool{
		"identityCard": true, "numberedCard": true, "buttonGridCard": true,
		"disclaimerRow": true, "bannerRow": true,
	}
	for _, name := range want {
		wantLevel := LevelAdvanced
		if simple[name] {
			wantLevel = LevelSimple
		}
		if levels[name] != wantLevel {
			t.Errorf("brick %s: level = %q, want %q", name, levels[name], wantLevel)
		}
	}
}

// Текст дисклеймера рендерится по строкам-абзацам, поэтому его параметр
// обязан быть multiline — иначе в UI обычный TextField не даст ввести \n.
func TestDisclaimerTextParamIsMultiline(t *testing.T) {
	svc := mustService(t)
	spec, ok := svc.Get("disclaimerRow")
	if !ok {
		t.Fatal("disclaimerRow not registered")
	}
	for _, p := range spec.Spec.Params {
		if p.Name == "text" {
			if !p.Multiline {
				t.Errorf("disclaimerRow.text Multiline = false, want true (UI textarea)")
			}
			return
		}
	}
	t.Fatal("disclaimerRow.text param not found")
}

// ThemeFields спецификаций: только известные ключи BlockTheme, баннеру
// тема не нужна, у кирпичей — только реально читаемые рендером поля.
// Плюс fontStack из BlockTheme применяется в ApplyTo.
func TestBrickSpecThemeFields(t *testing.T) {
	svc := mustService(t)
	known := map[string]bool{
		"fontStack": true, "accentColor": true, "dividerColor": true,
		"surfaceBg": true, "cellBg": true, "borderColor": true,
		"textColor": true, "mutedColor": true, "linkColor": true, "spacingPx": true,
	}
	byName := map[string][]string{}
	for _, spec := range svc.Specs() {
		byName[spec.Name] = spec.ThemeFields
		for _, key := range spec.ThemeFields {
			if !known[key] {
				t.Errorf("brick %s: unknown theme field %q", spec.Name, key)
			}
		}
	}
	contains := func(brick, key string) bool {
		for _, k := range byName[brick] {
			if k == key {
				return true
			}
		}
		return false
	}
	if len(byName["bannerRow"]) != 0 {
		t.Errorf("bannerRow theme fields = %v, want empty (image does not use theme)", byName["bannerRow"])
	}
	if !contains("numberedCard", "cellBg") || contains("numberedCard", "linkColor") || contains("numberedCard", "mutedColor") {
		t.Errorf("numberedCard theme fields = %v, want cellBg without link/muted", byName["numberedCard"])
	}
	if !contains("kvRow", "linkColor") || contains("kvRow", "surfaceBg") {
		t.Errorf("kvRow theme fields = %v, want linkColor without surfaceBg", byName["kvRow"])
	}
	if contains("identityCard", "mutedColor") {
		t.Errorf("identityCard theme fields = %v, mutedColor unused (greeting is textRow)", byName["identityCard"])
	}
	if !contains("disclaimerRow", "fontStack") || !contains("spacerRow", "spacingPx") {
		t.Errorf("font/spacing declarations missing: disclaimer=%v spacer=%v", byName["disclaimerRow"], byName["spacerRow"])
	}

	font := "Georgia,serif"
	got := models.BlockTheme{FontStack: &font}.ApplyTo(models.DefaultTheme())
	if got.FontStack != font {
		t.Errorf("BlockTheme fontStack not applied: got %q, want %q", got.FontStack, font)
	}
}

// Номер пункта списка — порядковый по видимым пунктам, поля num в
// спецификации и конфиге больше нет.
func TestNumberedCardNumberingFromOrder(t *testing.T) {
	svc := mustService(t)

	def, ok := svc.Get("numberedCard")
	if !ok {
		t.Fatal("numberedCard not registered")
	}
	for _, p := range def.Spec.Params {
		if p.Name != "items" {
			continue
		}
		for _, f := range p.ItemFields {
			if f.Name == "num" {
				t.Errorf("numberedCard items still has num field: %+v", p.ItemFields)
			}
		}
	}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{
		{InstanceID: "n1", Brick: "numberedCard", Enabled: true, Config: map[string]any{
			"title": "Материалы",
			"items": []any{
				map[string]any{"text": "Первый"},
				map[string]any{"text": "   "},
				map[string]any{"text": "Второй"},
			},
		}},
	}, map[string]any{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !strings.Contains(out, "01") || !strings.Contains(out, "02") || strings.Contains(out, "03") {
		t.Errorf("numbering must come from order of visible items (01, 02)\n%s", out)
	}
}

func TestCompileTemplateBlocksAndRows(t *testing.T) {
	svc := mustService(t)
	ctx := models.RenderContext{Theme: models.DefaultTheme()}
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
	for _, want := range []string{"ivanov@sealur.ru", "Офис &lt;Москва&gt;", "С уважением,"} {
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
