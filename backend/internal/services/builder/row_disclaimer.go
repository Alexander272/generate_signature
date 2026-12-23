package builder

import (
	"html/template"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func disclaimerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "disclaimerRow",
			Title:       "Дисклеймер",
			Description: "Текст из нескольких абзацев (уведомления об ЭДО и т.п.): каждая строка текста становится отдельным абзацем.",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelSimple,
			ThemeFields: []string{"mutedColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Multiline: true, Placeholder: "Настоящим уведомляем…", Help: "Каждая строка — отдельный абзац"},
				{Name: "bold", Label: "Жирный", Type: ParamBool, Default: true},
				{Name: "italic", Label: "Курсив", Type: ParamBool, Default: true},
				{Name: "muted", Label: "Приглушённый цвет", Type: ParamBool, Default: false},
				{Name: "topPx", Label: "Отступ сверху (px)", Type: ParamInt, Default: 20, Help: "0 — без отступа"},
			},
		},
		Render: renderDisclaimerRow,
	}
}

// func disclaimerRowDef() BrickDefinition {
// 	return BrickDefinition{
// 		Spec: BrickSpec{
// 			Name:        "disclaimerRow",
// 			Title:       "Дисклеймер",
// 			Description: "Мелкий приглушённый текст (уведомления об ЭДО и т.п.), переносы строк сохраняются.",
// 			Category:    "text",
// 			Kind:        KindRow,
// 			Level:       LevelAdvanced,
// 			Params: []ParamSpec{
// 				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "Настоящим уведомляем…"},
// 			},
// 		},
// 		Render: renderDisclaimerRow,
// 	}
// }

type disclaimerRowConfig struct {
	Text   string `json:"text"`
	Bold   bool   `json:"bold"`
	Italic bool   `json:"italic"`
	Muted  bool   `json:"muted"`
	TopPx  int    `json:"topPx"`
}

func renderDisclaimerRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[disclaimerRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(disclaimerRow(ctx.Theme, resolveValue(cfg.Text, ctx), cfg)), nil
}

// disclaimerRow — абзацы <p>, по одному на непустую строку текста.
// Отступы абзацев в px: em в Outlook ведёт себя непредсказуемо.
func disclaimerRow(th models.Theme, text string, o disclaimerRowConfig) template.HTML {
	paragraphs := make([]string, 0, 4)
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			paragraphs = append(paragraphs, line)
		}
	}
	if len(paragraphs) == 0 {
		return ""
	}
	th = models.EffectiveTheme(th)

	var textStyle strings.Builder
	if o.Bold {
		textStyle.WriteString("font-weight:700;")
	}
	if o.Italic {
		textStyle.WriteString("font-style:italic;")
	}
	if o.Muted {
		textStyle.WriteString("color:")
		textStyle.WriteString(esc(th.MutedColor))
		textStyle.WriteString(";")
	}

	top := o.TopPx
	if top < 0 {
		top = 0
	}

	var b strings.Builder
	b.WriteString(`<tr><td style="border:0;padding:`)
	b.WriteString(strconv.Itoa(top))
	b.WriteString(`px 0 0 0;font-family:`)
	b.WriteString(esc(th.FontStack))
	b.WriteString(`;font-size:12px;line-height:17px;">`)
	for i, p := range paragraphs {
		margin := "0 0 6px 0"
		if i == len(paragraphs)-1 {
			margin = "0"
		}
		b.WriteString(`<p style="margin:`)
		b.WriteString(margin)
		b.WriteString(`;`)
		b.WriteString(textStyle.String())
		b.WriteString(`">`)
		b.WriteString(esc(p))
		b.WriteString(`</p>`)
	}
	b.WriteString(`</td></tr>`)
	return template.HTML(b.String())
}

// disclaimerRow — мелкий приглушённый текст; переносы строк в исходном
// тексте превращаются в <br>.
// func disclaimerRow(th models.Theme, s string) template.HTML {
// 	if strings.TrimSpace(s) == "" {
// 		return ""
// 	}
// 	th = models.EffectiveTheme(th)
// 	inner := strings.ReplaceAll(esc(s), "\n", "<br>")

// 	var b strings.Builder
// 	b.WriteString(`<tr><td style="border:0;padding:0 0 4px 0;font-family:`)
// 	b.WriteString(esc(th.FontStack))
// 	b.WriteString(`;font-size:11px;line-height:15px;color:`)
// 	b.WriteString(esc(th.MutedColor))
// 	b.WriteString(`;">`)
// 	b.WriteString(inner)
// 	b.WriteString(`</td></tr>`)
// 	return template.HTML(b.String())
// }
