package builder

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// numberedCardDef — готовый блок «Нумерованный список» (режим LevelSimple).
// Цвета шапки и номеров берутся из BlockTheme блока.
func numberedCardDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "numberedCard",
			Title:       "Нумерованный список",
			Description: "Карточка с цветной шапкой и строками 01, 02… со ссылками.",
			Category:    "blocks",
			Kind:        KindStandaloneBlock,
			Level:       LevelSimple,
			Params: []ParamSpec{
				{Name: "title", Label: "Заголовок", Type: ParamString, AllowFieldRef: true, Placeholder: "Заголовок блока"},
				{Name: "items", Label: "Пункты", Type: ParamItems, Required: true, ItemFields: []ParamSpec{
					{Name: "num", Label: "Номер", Type: ParamString, Help: "Пусто — проставится автоматически (01, 02…)"},
					{Name: "text", Label: "Текст", Type: ParamString, Required: true},
					{Name: "href", Label: "Ссылка", Type: ParamString, Placeholder: "https://..."},
				}},
			},
		},
		Render: renderNumberedCard,
	}
}

func renderNumberedCard(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[models.NumberedCardConfig](blk.Config)
	if err != nil {
		return "", err
	}
	title := resolveValue(cfg.Title, ctx)
	if title == "" {
		title = ctx.Block.Title
	}
	items := cfg.Items
	if len(items) == 0 {
		items = ctx.Block.Items
	}
	return string(numberedCard(ctx.Theme, title, items)), nil
}

func numberedCard(th models.Theme, title string, items []models.NumberedItem) template.HTML {
	var valid []models.NumberedItem
	for _, it := range items {
		if strings.TrimSpace(it.Text) != "" {
			valid = append(valid, it)
		}
	}
	if len(valid) == 0 {
		return ""
	}

	th = models.EffectiveTheme(th)
	safeAccent := esc(th.AccentColor)
	safeBorder := esc(th.BorderColor)
	safeCellBg := esc(th.CellBg)
	safeText := esc(th.TextColor)
	safeFont := esc(th.FontStack)

	var b strings.Builder
	b.WriteString(tableTag(true, "border:1px solid "+safeBorder+";"))

	if strings.TrimSpace(title) != "" {
		b.WriteString(`<tr><td style="border:0;background-color:`)
		b.WriteString(safeAccent)
		b.WriteString(`;padding:12px 18px;font-family:`)
		b.WriteString(safeFont)
		b.WriteString(`;font-size:13px;font-weight:700;line-height:18px;color:#ffffff;letter-spacing:0.5px;text-transform:uppercase;">`)
		b.WriteString(esc(title))
		b.WriteString(`</td></tr>`)
	}

	for i, it := range valid {
		num := strings.TrimSpace(it.Num)
		if num == "" {
			num = fmt.Sprintf("%02d", i+1)
		}
		hasBottom := i < len(valid)-1
		safeHref := strings.TrimSpace(it.Href)
		hasLink := safeHref != "" && isWeb(safeHref)

		b.WriteString(`<tr><td style="border:0;padding:0;">`)
		b.WriteString(tableTag(true, ""))
		b.WriteString(`<tr>`)

		b.WriteString(`<td width="52" valign="top" style="border:0;border-right:1px solid `)
		b.WriteString(safeBorder)
		b.WriteByte(';')
		if hasBottom {
			b.WriteString(`border-bottom:1px solid `)
			b.WriteString(safeBorder)
			b.WriteByte(';')
		}
		b.WriteString(`background-color:`)
		b.WriteString(safeCellBg)
		b.WriteString(`;padding:12px 14px;font-family:`)
		b.WriteString(safeFont)
		b.WriteString(`;font-size:18px;font-weight:700;line-height:20px;color:`)
		b.WriteString(safeAccent)
		b.WriteString(`;">`)
		b.WriteString(esc(num))
		b.WriteString(`</td>`)

		b.WriteString(`<td valign="middle" style="border:0;`)
		if hasBottom {
			b.WriteString(`border-bottom:1px solid `)
			b.WriteString(safeBorder)
			b.WriteByte(';')
		}
		b.WriteString(`padding:12px 16px;font-family:`)
		b.WriteString(safeFont)
		b.WriteString(`;font-size:13px;line-height:18px;color:`)
		b.WriteString(safeText)
		b.WriteString(`;">`)

		if hasLink {
			b.WriteString(`<a href="`)
			b.WriteString(esc(safeHref))
			b.WriteString(`" style="text-decoration:none;color:`)
			b.WriteString(safeText)
			b.WriteString(`;font-weight:600;display:block;">`)
			b.WriteString(esc(it.Text))
			b.WriteString(`</a>`)
		} else {
			b.WriteString(`<span style="color:`)
			b.WriteString(safeText)
			b.WriteString(`;font-weight:600;">`)
			b.WriteString(esc(it.Text))
			b.WriteString(`</span>`)
		}

		b.WriteString(`</td></tr></table></td></tr>`)
	}

	b.WriteString(`</table>`)
	return template.HTML(b.String())
}
