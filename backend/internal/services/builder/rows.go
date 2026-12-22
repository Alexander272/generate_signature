package builder

import (
	"html/template"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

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
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "ООО \"Силур\""},
			},
		},
		Render: renderTextRow,
	}
}

func mutedRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "mutedRow",
			Title:       "Приглушённая строка",
			Description: "Строка серым цветом (подходит для «С уважением,» и подписей).",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "С уважением,"},
			},
		},
		Render: renderMutedRow,
	}
}

func boldRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "boldRow",
			Title:       "Жирная строка",
			Description: "Выделенная строка жирным шрифтом. Цвет задаётся темой блока (акцентный).",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true},
			},
		},
		Render: renderBoldRow,
	}
}

func kvRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "kvRow",
			Title:       "Подпись и значение",
			Description: "Пара «Подпись: значение» с опциональной ссылкой (mailto/tel/http). Цвет подписи и ссылки задаётся темой блока.",
			Category:    "contacts",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "label", Label: "Подпись", Type: ParamString, Required: true, Placeholder: "E-Mail:"},
				{Name: "value", Label: "Значение", Type: ParamString, Required: true, AllowFieldRef: true},
				{Name: "href", Label: "Ссылка", Type: ParamString, AllowFieldRef: true, Placeholder: "mailto:... или https://..."},
			},
		},
		Render: renderKVRow,
	}
}

func logoRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "logoRow",
			Title:       "Логотип / картинка",
			Description: "Строка с PNG/JPEG по прямой ссылке, фиксированной шириной и alt.",
			Category:    "media",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "src", Label: "URL картинки", Type: ParamFieldRef, Required: true, Placeholder: "https://.../logo.png"},
				{Name: "href", Label: "Ссылка при клике", Type: ParamFieldRef, Placeholder: "https://..."},
				{Name: "alt", Label: "Alt-текст", Type: ParamString, Required: true, AllowFieldRef: true},
				{Name: "width", Label: "Ширина (px)", Type: ParamInt, Required: true, Default: 140},
			},
		},
		Render: renderLogoRow,
	}
}

func bannerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "bannerRow",
			Title:       "Баннер на всю ширину",
			Description: "Картинка во всю ширину блока (верхний баннер подписи), опционально со ссылкой.",
			Category:    "media",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "src", Label: "URL баннера", Type: ParamFieldRef, Required: true, Placeholder: "https://.../banner.png"},
				{Name: "href", Label: "Ссылка при клике", Type: ParamFieldRef, Placeholder: "https://..."},
				{Name: "alt", Label: "Alt-текст", Type: ParamString, Required: true, AllowFieldRef: true},
			},
		},
		Render: renderBannerRow,
	}
}

func disclaimerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "disclaimerRow",
			Title:       "Дисклеймер",
			Description: "Мелкий приглушённый текст (уведомления об ЭДО и т.п.), переносы строк сохраняются.",
			Category:    "text",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "text", Label: "Текст", Type: ParamString, Required: true, AllowFieldRef: true, Placeholder: "Настоящим уведомляем…"},
			},
		},
		Render: renderDisclaimerRow,
	}
}

func spacerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "spacerRow",
			Title:       "Отступ",
			Description: "Пустая строка-разделитель заданной высоты.",
			Category:    "layout",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			Params: []ParamSpec{
				{Name: "heightPx", Label: "Высота (px)", Type: ParamInt, Help: "Пусто или 0 — шаг темы"},
			},
		},
		Render: renderSpacerRow,
	}
}

type textRowConfig struct {
	Text string `json:"text"`
}

func renderTextRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(textRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}

func renderMutedRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(mutedRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}

func renderBoldRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(boldRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
}

type kvRowConfig struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Href  string `json:"href"`
}

func renderKVRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[kvRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	value := resolveValue(cfg.Value, ctx)
	// Self-link: значение и ссылка заданы одним текстом конфига (строка сайта
	// у identityCard: value == href == "{{companyWebsite}}"). Видимый текст
	// показываем без схемы — но только после resolveValue: резать префикс в
	// expandIdentityCard нельзя, там ещё плейсхолдер, и TrimPrefix на нём —
	// no-op (подстановка случится здесь). Сравнение именно сырых строк
	// конфига: у E-Mail значение и mailto:-ссылка разные — там обрезки нет.
	if cfg.Value != "" && cfg.Value == cfg.Href {
		value = strings.TrimPrefix(strings.TrimPrefix(value, "https://"), "http://")
	}
	return string(kvRow(ctx.Theme, cfg.Label, value, resolveValue(cfg.Href, ctx))), nil
}

type logoRowConfig struct {
	Src   string `json:"src"`
	Href  string `json:"href"`
	Alt   string `json:"alt"`
	Width int    `json:"width"`
}

func renderLogoRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[logoRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(logoRow(resolveValue(cfg.Src, ctx), resolveValue(cfg.Href, ctx), resolveValue(cfg.Alt, ctx), cfg.Width)), nil
}

type bannerRowConfig struct {
	Src  string `json:"src"`
	Href string `json:"href"`
	Alt  string `json:"alt"`
}

func renderBannerRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[bannerRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(bannerRow(resolveValue(cfg.Src, ctx), resolveValue(cfg.Href, ctx), resolveValue(cfg.Alt, ctx))), nil
}

func renderDisclaimerRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[textRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(disclaimerRow(ctx.Theme, resolveValue(cfg.Text, ctx))), nil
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

func textRow(th models.Theme, s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return rowHTML(th, esc(s))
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

func kvRow(th models.Theme, label, value, href string) template.HTML {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	th = models.EffectiveTheme(th)
	var b strings.Builder
	b.WriteString(`<span style="font-weight:700;color:`)
	b.WriteString(esc(th.AccentColor))
	b.WriteString(`;">`)
	b.WriteString(esc(label))
	b.WriteString(`</span> `)

	safeHref := strings.TrimSpace(href)
	if safeHref != "" && isSafeLink(safeHref) {
		b.WriteString(`<a href="`)
		b.WriteString(esc(safeHref))
		b.WriteString(`" style="color:`)
		b.WriteString(esc(th.LinkColor))
		b.WriteString(`;text-decoration:none;">`)
		b.WriteString(esc(value))
		b.WriteString(`</a>`)
	} else {
		b.WriteString(esc(value))
	}
	return rowHTML(th, b.String())
}

func logoRow(src, href, alt string, width int) template.HTML {
	box := imageBox(src, href, alt, width)
	if box == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<tr><td style="border:0;padding:0;">`)
	b.WriteString(string(box))
	b.WriteString(`</td></tr>`)
	return template.HTML(b.String())
}

// bannerRow — картинка на всю ширину блока (в отличие от logoRow с
// фиксированной шириной).
func bannerRow(src, href, alt string) template.HTML {
	if !isWeb(src) {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<tr><td style="border:0;padding:0;">`)

	safeHref := strings.TrimSpace(href)
	if safeHref != "" && isWeb(safeHref) {
		b.WriteString(`<a href="`)
		b.WriteString(esc(safeHref))
		b.WriteString(`" style="text-decoration:none;border:0;">`)
	}
	b.WriteString(`<img src="`)
	b.WriteString(esc(strings.TrimSpace(src)))
	b.WriteString(`" width="100%" alt="`)
	b.WriteString(esc(alt))
	b.WriteString(`" style="display:block;width:100%;height:auto;border:0;">`)
	if safeHref != "" && isWeb(safeHref) {
		b.WriteString(`</a>`)
	}

	b.WriteString(`</td></tr>`)
	return template.HTML(b.String())
}

// disclaimerRow — мелкий приглушённый текст; переносы строк в исходном
// тексте превращаются в <br>.
func disclaimerRow(th models.Theme, s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	th = models.EffectiveTheme(th)
	inner := strings.ReplaceAll(esc(s), "\n", "<br>")

	var b strings.Builder
	b.WriteString(`<tr><td style="border:0;padding:0 0 4px 0;font-family:`)
	b.WriteString(esc(th.FontStack))
	b.WriteString(`;font-size:11px;line-height:15px;color:`)
	b.WriteString(esc(th.MutedColor))
	b.WriteString(`;">`)
	b.WriteString(inner)
	b.WriteString(`</td></tr>`)
	return template.HTML(b.String())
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
