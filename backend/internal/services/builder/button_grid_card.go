package builder

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// buttonGridCardDef — готовый блок «Сетка кнопок» (режим LevelSimple).
// Фон, рамка и цвета берутся из BlockTheme блока.
func buttonGridCardDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "buttonGridCard",
			Title:       "Сетка кнопок",
			Description: "Кнопки-ссылки в несколько колонок на мягком фоне.",
			Category:    "blocks",
			Kind:        KindStandaloneBlock,
			Level:       LevelSimple,
			ThemeFields: []string{"surfaceBg", "accentColor", "borderColor", "textColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "title", Label: "Заголовок", Type: ParamString, AllowFieldRef: true, Placeholder: "Заголовок блока"},
				{Name: "columns", Label: "Колонок", Type: ParamInt, Default: 2, Help: "От 1 до 4"},
				{Name: "items", Label: "Кнопки", Type: ParamItems, Required: true, ItemFields: []ParamSpec{
					{Name: "text", Label: "Текст кнопки", Type: ParamString, Required: true},
					{Name: "href", Label: "Ссылка", Type: ParamString, Placeholder: "https://..."},
				}},
				{Name: "topPx", Label: "Отступ сверху (px)", Type: ParamInt, Default: 20, Help: "0 — без отступа"},
			},
		},
		Render: renderButtonGridCard,
	}
}

type buttonGridCardConfig struct {
	Title   string                  `json:"title"`
	Columns int                     `json:"columns"`
	Items   []models.GridButtonItem `json:"items"`
	TopPx   int                     `json:"topPx"`
}

func renderButtonGridCard(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[buttonGridCardConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(buttonGridCard(ctx.Theme, resolveValue(cfg.Title, ctx), cfg)), nil
}

func buttonGridCard(th models.Theme, title string, cfg buttonGridCardConfig) template.HTML {
	items := make([]models.GridButtonItem, 0, len(cfg.Items))
	for _, it := range cfg.Items {
		if strings.TrimSpace(it.Text) != "" {
			items = append(items, it)
		}
	}
	if len(items) == 0 {
		return ""
	}

	cols := cfg.Columns
	if cols < 1 {
		cols = 1
	}
	if cols > 4 {
		cols = 4
	}
	colStr := strconv.Itoa(cols)
	th = models.EffectiveTheme(th)
	font := esc(th.FontStack)

	var b strings.Builder
	b.WriteString(`<table cellpadding="0" cellspacing="0" border="0" width="100%" style="border-collapse:collapse;max-width:600px;">`)

	// Отступ сверху.
	if cfg.TopPx > 0 {
		b.WriteString(`<tr><td height="`)
		b.WriteString(strconv.Itoa(cfg.TopPx))
		b.WriteString(`" style="border:0;padding:0;font-size:1px;line-height:1px;">&nbsp;</td></tr>`)
	}

	// Подложка с закруглением. Закругление рисуется на самой ячейке подложки,
	// а не на рамках кнопок: в Outlook его всё равно нет.
	b.WriteString(`<tr><td style="border:0;background-color:`)
	b.WriteString(esc(th.SurfaceBg))
	b.WriteString(`;border-radius:12px;padding:0 0 8px 0;">`)
	b.WriteString(`<table cellspacing="4" cellpadding="2" border="0" style="font-family:`)
	b.WriteString(esc(th.FontStack))
	b.WriteString(`;font-size:14px;">`)

	if strings.TrimSpace(title) != "" {
		b.WriteString(`<tr><td colspan="`)
		b.WriteString(colStr)
		b.WriteString(`" style="border:0;"><p style="margin:6px 0;font-family:`)
		b.WriteString(font)
		b.WriteString(`;font-size:16px;font-style:italic;font-weight:700;text-align:center;color:`)
		b.WriteString(esc(th.TextColor))
		b.WriteString(`;">`)
		b.WriteString(esc(title))
		b.WriteString(`</p></td></tr>`)
	}

	width := strconv.Itoa(100 / cols)
	for i := 0; i < len(items); i += cols {
		b.WriteString(`<tr>`)
		for j := 0; j < cols; j++ {
			b.WriteString(`<td width="`)
			b.WriteString(width)
			b.WriteString(`%" valign="top" style="border:0;font-family:`)
			b.WriteString(font)
			b.WriteString(`;font-size:14px;">`)
			if i+j < len(items) {
				writeGridButton(&b, th, items[i+j])
			}
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr>`)
	}

	b.WriteString(`</table></td></tr></table>`)
	return template.HTML(b.String())
}

// writeGridButton выводит кнопку в двух вариантах. Outlook (Word-движок) не
// умеет border-radius и display:block на ссылке, поэтому ему отдаётся простая
// ссылка с отступом, остальным клиентам — «кнопка» с рамкой на самой ссылке
// (так вся площадь кнопки кликабельна). Условные комментарии должны дойти до
// итогового HTML: их не должен вырезать минификатор или санитайзер.
func writeGridButton(b *strings.Builder, th models.Theme, it models.GridButtonItem) {
	label := esc(it.Text)
	href := strings.TrimSpace(it.Href)
	accent := esc(th.AccentColor)

	if href == "" || !isWeb(href) {
		b.WriteString(`<span style="display:block;padding:6px;text-align:center;font-family:`)
		b.WriteString(esc(th.FontStack))
		b.WriteString(`;font-size:14px;color:`)
		b.WriteString(accent)
		b.WriteString(`;">`)
		b.WriteString(label)
		b.WriteString(`</span>`)
		return
	}
	safeHref := esc(href)

	fmt.Fprintf(b,
		`<!--[if mso]><a href="%[1]s" style="font-family:%[2]s;font-size:14px;color:%[3]s;display:block;padding:6px;">%[4]s</a><![endif]-->`+
			`<!--[if !mso]><!--><a href="%[1]s" style="font-family:%[2]s;font-size:14px;color:%[3]s;display:block;border-radius:12px;padding:6px;text-align:center;border:1px solid %[5]s;text-decoration:underline;">%[4]s</a><!--<![endif]-->`,
		safeHref, esc(th.FontStack), accent, label, esc(th.BorderColor))
}
