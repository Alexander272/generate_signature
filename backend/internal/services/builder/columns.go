package builder

import (
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// twoColumnsDef — контейнер «Несколько колонок» (режим LevelAdvanced).
// Дочерние блоки задаются через TemplateBlock.Columns: каждая вложенная
// последовательность рендерится в свою ячейку. Колонки рассчитаны на
// кирпичики-строки (KindRow) — их <tr>-фрагменты вставляются в таблицу
// колонки без дополнительной обёртки.
func twoColumnsDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "twoColumns",
			Title:       "Несколько колонок",
			Description: "Раскладывает блоки по колонкам слева направо, с вертикальным разделителем между ними.",
			Category:    "layout",
			Kind:        KindStandaloneBlock,
			Level:       LevelAdvanced,
			// Свои поля — разделитель и шаг; font/text каскадируются детям-строкам.
			ThemeFields: []string{"dividerColor", "spacingPx", "textColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "gapPx", Label: "Отступ между колонками (px)", Type: ParamInt, Help: "Пусто — двойной шаг темы"},
			},
		},
		Render: renderTwoColumns,
	}
}

func renderTwoColumns(ctx models.RenderContext, blk models.TemplateBlock, renderBlocks func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[models.TwoColumnsConfig](blk.Config)
	if err != nil {
		return "", err
	}

	th := models.EffectiveTheme(ctx.Theme)
	gapPx := cfg.GapPx
	if gapPx <= 0 {
		gapPx = th.SpacingPx * 2
	}
	divider := cfg.Divider == nil || *cfg.Divider

	// Пустые колонки (все строки скрылись по пустым данным) не рендерятся,
	// чтобы не оставлять пустых ячеек с разделителем.
	var cols []string
	for _, col := range blk.Columns {
		frag, err := renderBlocks(col)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(frag) != "" {
			cols = append(cols, frag)
		}
	}
	if len(cols) == 0 {
		return "", nil
	}

	var b strings.Builder
	b.WriteString(tableTag(false, ""))
	b.WriteString(`<tr>`)
	for i, col := range cols {
		padL, padR := 0, 0
		if i > 0 {
			padL = gapPx
		}
		if i < len(cols)-1 {
			padR = gapPx
		}

		b.WriteString(`<td valign="middle" style="border:0;`)
		if divider && i < len(cols)-1 {
			b.WriteString(`border-right:3px solid `)
			b.WriteString(esc(th.DividerColor))
			b.WriteString(`;`)
		}
		fmt.Fprintf(&b, `padding:4px %dpx 4px %dpx;">`, padR, padL)
		b.WriteString(tableTag(false, ""))
		b.WriteString(col)
		b.WriteString(`</table></td>`)
	}
	b.WriteString(`</tr></table>`)
	return b.String(), nil
}
