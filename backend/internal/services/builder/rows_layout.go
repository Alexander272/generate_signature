package builder

import (
	"html/template"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func spacerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "spacerRow",
			Title:       "Отступ",
			Description: "Пустая строка-разделитель заданной высоты.",
			Category:    "layout",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			ThemeFields: []string{"spacingPx"},
			Params: []ParamSpec{
				{Name: "heightPx", Label: "Высота (px)", Type: ParamInt, Help: "Пусто или 0 — шаг темы"},
			},
		},
		Render: renderSpacerRow,
	}
}

type spacerRowConfig struct {
	HeightPx int `json:"heightPx"`
}

func renderSpacerRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[spacerRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(spacerRow(ctx.Theme, cfg.HeightPx)), nil
}

// spacerRow — пустая строка высотой heightPx (0 — шаг темы).
func spacerRow(th models.Theme, heightPx int) template.HTML {
	h := heightPx
	if h <= 0 {
		h = models.EffectiveTheme(th).SpacingPx
	}
	var b strings.Builder
	b.WriteString(`<tr><td height="`)
	b.WriteString(strconv.Itoa(h))
	b.WriteString(`" style="border:0;padding:0;font-size:1px;line-height:1px;">&nbsp;</td></tr>`)
	return template.HTML(b.String())
}
