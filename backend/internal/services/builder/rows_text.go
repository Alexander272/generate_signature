package builder

import (
	"html/template"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

type textRowConfig struct {
	Text string `json:"text"`
}

// Кирпичики-строки (режим LevelAdvanced). Адаптеры render*Row отдают голый
// <tr>-фрагмент: на верхнем уровне его в таблицу оборачивает CompileTemplate,
// внутри контейнера — сам контейнер. Значения параметров проходят через
// resolveValue — подстановка плейсхолдеров вида "{{email}}" и чистка
// разделителей при пустых данных.

func textRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "textRow",
			Title:       "Обычная строка",
			Description: "Выводит строку текста. Скрывается, если значение пустое.",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			ThemeFields: []string{"textColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "ООО \"Силур\""},
			},
		},
		Render: renderTextRow,
	}
}

func renderTextRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(textRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}
func textRow(th models.Theme, s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return rowHTML(th, esc(s))
}

// MuttedRow

func mutedRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "mutedRow",
			Title:       "Приглушённая строка",
			Description: "Строка серым цветом (подходит для «С уважением,» и подписей).",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			ThemeFields: []string{"mutedColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "С уважением,"},
			},
		},
		Render: renderMutedRow,
	}
}

func renderMutedRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(mutedRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}
func mutedRow(th models.Theme, s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	th = models.EffectiveTheme(th)
	var b strings.Builder
	b.WriteString(`<span style="color:`)
	b.WriteString(esc(th.MutedColor))
	b.WriteString(`;">`)
	b.WriteString(esc(s))
	b.WriteString(`</span>`)
	return rowHTML(th, b.String())
}

// BoldRow

func boldRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "boldRow",
			Title:       "Жирная строка",
			Description: "Выделенная строка жирным шрифтом. Цвет задаётся темой блока (акцентный).",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			ThemeFields: []string{"accentColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true},
			},
		},
		Render: renderBoldRow,
	}
}

func renderBoldRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(boldRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}

func boldRow(th models.Theme, s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	th = models.EffectiveTheme(th)
	var b strings.Builder
	b.WriteString(`<strong style="font-weight:700;color:`)
	b.WriteString(esc(th.AccentColor))
	b.WriteString(`;">`)
	b.WriteString(esc(s))
	b.WriteString(`</strong>`)
	return rowHTML(th, b.String())
}
