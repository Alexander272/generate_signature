package builder

import (
	"html/template"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// bannerRowDef — единственный медиа-кирпич (LevelSimple: картинку обычный
// пользователь добавляет целиком, не уходя в конструктор).
// Отдельного logoRow больше нет: для пользователя «логотип» и «баннер»
// не отличались, разница была только в ширине — она здесь параметр:
// width > 0 — фиксированная ширина картинки (логотип), пусто/0 — во всю
// ширину блока (баннер).
func bannerRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "bannerRow",
			Title:       "Баннер / картинка",
			Description: "Картинка по прямой ссылке: во всю ширину блока или фиксированной шириной (логотип), опционально со ссылкой.",
			Category:    "media",
			Kind:        KindRow,
			Level:       LevelSimple,
			Params: []ParamSpec{
				{Name: "src", Label: "URL картинки", Type: ParamFieldRef, Required: true, Placeholder: "https://.../banner.png"},
				{Name: "href", Label: "Ссылка при клике", Type: ParamFieldRef, Placeholder: "https://..."},
				{Name: "alt", Label: "Alt-текст", Type: ParamString, Required: true, AllowFieldRef: true},
				{Name: "width", Label: "Ширина (px)", Type: ParamInt, Help: "Пусто или 0 — во всю ширину блока; значение — фиксированная ширина (логотип)"},
			},
		},
		Render: renderBannerRow,
	}
}

type bannerRowConfig struct {
	Src   string `json:"src"`
	Href  string `json:"href"`
	Alt   string `json:"alt"`
	Width int    `json:"width"`
}

func renderBannerRow(ctx models.RenderContext, blk models.TemplateBlock, _ func([]models.TemplateBlock) (string, error)) (string, error) {
	cfg, err := DecodeConfig[bannerRowConfig](blk.Config)
	if err != nil {
		return "", err
	}
	return string(bannerRow(resolveValue(cfg.Src, ctx), resolveValue(cfg.Href, ctx), resolveValue(cfg.Alt, ctx), cfg.Width)), nil
}

// bannerRow — картинка по прямой ссылке: с заданной шириной — фиксированного
// размера (логотип, через imageBox), без неё — на всю ширину блока.
func bannerRow(src, href, alt string, width int) template.HTML {
	if width > 0 {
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
