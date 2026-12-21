package builder

import (
	"html/template"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// buttonGridCardDef — готовый блок «Сетка кнопок» (режим LevelSimple).
// Фон, рамка и цвета текста берутся из BlockTheme блока.
func buttonGridCardDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "buttonGridCard",
			Title:       "Сетка кнопок (2 колонки)",
			Description: "Двухколоночная сетка кнопок-ссылок на мягком фоне.",
			Category:    "blocks",
			Kind:        KindStandaloneBlock,
			Level:       LevelSimple,
			Params: []ParamSpec{
				{Name: "title", Label: "Заголовок", Type: ParamString, AllowFieldRef: true, Placeholder: "Заголовок блока"},
				{Name: "items", Label: "Кнопки", Type: ParamItems, Required: true, ItemFields: []ParamSpec{
					{Name: "text", Label: "Текст кнопки", Type: ParamString, Required: true},
					{Name: "href", Label: "Ссылка", Type: ParamString, Placeholder: "https://..."},
				}},
			},
		},
		Render: renderButtonGridCard,
	}
}

func renderButtonGridCard(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[models.ButtonGridConfig](blk.Config)
	if err != nil {
		return "", err
	}
	title := resolveValue(cfg.Title, ctx)
	if title == "" {
		title = ctx.Block.Title
	}
	items := cfg.Items
	if len(items) == 0 && len(ctx.Block.Items) > 0 {
		items = make([]models.GridButtonItem, 0, len(ctx.Block.Items))
		for _, it := range ctx.Block.Items {
			items = append(items, models.GridButtonItem{Text: it.Text, Href: it.Href})
		}
	}
	return string(buttonGridCard(ctx.Theme, title, items)), nil
}

func buttonGridCard(th models.Theme, title string, items []models.GridButtonItem) template.HTML {
	var valid []models.GridButtonItem
	for _, it := range items {
		if strings.TrimSpace(it.Text) != "" {
			valid = append(valid, it)
		}
	}
	if len(valid) == 0 {
		return ""
	}

	th = models.EffectiveTheme(th)
	safeSurface := esc(th.SurfaceBg)
	safeBorder := esc(th.BorderColor)
	safeAccent := esc(th.AccentColor)
	safeText := esc(th.TextColor)
	safeFont := esc(th.FontStack)

	var b strings.Builder
	b.WriteString(tableTag(true, "max-width:600px;background-color:"+safeSurface+";"))

	if strings.TrimSpace(title) != "" {
		b.WriteString(`<tr><td colspan="2" align="center" style="border:0;padding:12px 16px 8px 16px;font-family:`)
		b.WriteString(safeFont)
		b.WriteString(`;font-size:15px;font-style:italic;font-weight:700;line-height:20px;color:`)
		b.WriteString(safeText)
		b.WriteString(`;">`)
		b.WriteString(esc(title))
		b.WriteString(`</td></tr>`)
	}

	b.WriteString(`<tr><td colspan="2" style="border:0;padding:4px 10px 12px 10px;">`)
	b.WriteString(tableTag(true, ""))

	for i := 0; i < len(valid); i += 2 {
		b.WriteString(`<tr>`)
		writeGridCell(&b, th, valid[i], safeBorder, safeAccent, `padding:4px 5px 4px 0;`)
		if i+1 < len(valid) {
			writeGridCell(&b, th, valid[i+1], safeBorder, safeAccent, `padding:4px 0 4px 5px;`)
		} else {
			b.WriteString(`<td width="50%" style="border:0;padding:4px 0 4px 5px;">&nbsp;</td>`)
		}
		b.WriteString(`</tr>`)
	}

	b.WriteString(`</table></td></tr></table>`)
	return template.HTML(b.String())
}

func writeGridCell(b *strings.Builder, th models.Theme, it models.GridButtonItem, safeBorder, safeAccent, cellPad string) {
	b.WriteString(`<td width="50%" valign="middle" style="border:0;`)
	b.WriteString(cellPad)
	b.WriteString(`">`)
	b.WriteString(tableTag(true, ""))
	b.WriteString(`<tr><td align="center" style="border:1px solid `)
	b.WriteString(safeBorder)
	b.WriteString(`;border-radius:10px;background-color:#ffffff;padding:8px 10px;font-family:`)
	b.WriteString(esc(th.FontStack))
	b.WriteString(`;font-size:13px;font-weight:600;line-height:18px;color:`)
	b.WriteString(safeAccent)
	b.WriteString(`;">`)

	safeHref := strings.TrimSpace(it.Href)
	if safeHref != "" && isWeb(safeHref) {
		b.WriteString(`<a href="`)
		b.WriteString(esc(safeHref))
		b.WriteString(`" style="color:`)
		b.WriteString(safeAccent)
		b.WriteString(`;text-decoration:none;display:block;">`)
		b.WriteString(esc(it.Text))
		b.WriteString(`</a>`)
	} else {
		b.WriteString(esc(it.Text))
	}

	b.WriteString(`</td></tr></table></td>`)
}
