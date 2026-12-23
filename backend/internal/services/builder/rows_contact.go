package builder

import (
	"html/template"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

func kvRowDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "kvRow",
			Title:       "Подпись и значение",
			Description: "Пара «Подпись: значение» с опциональной ссылкой (mailto/tel/http). Цвет подписи и ссылки задаётся темой блока.",
			Category:    "contacts",
			Kind:        KindRow,
			Level:       LevelAdvanced,
			ThemeFields: []string{"accentColor", "linkColor", "textColor", "fontStack"},
			Params: []ParamSpec{
				{Name: "label", Label: "Подпись", Type: ParamString, Required: true, Placeholder: "E-Mail:"},
				{Name: "value", Label: "Значение", Type: ParamString, Required: true, AllowFieldRef: true},
				{Name: "href", Label: "Ссылка", Type: ParamString, AllowFieldRef: true, Placeholder: "mailto:... или https://..."},
				{Name: "hasTelegram", Label: "Иконка Telegram", Type: ParamBool, AllowFieldRef: true, Help: "Иконка после значения; можно привязать к полю данных строки (напр. {{hasTelegram}})"},
				{Name: "hasWhatsApp", Label: "Иконка WhatsApp", Type: ParamBool, AllowFieldRef: true, Help: "Иконка после значения; можно привязать к полю данных строки (напр. {{hasWhatsApp}})"},
			},
		},
		Render: renderKVRow,
	}
}

type kvRowConfig struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Href  string `json:"href"`
	// Иконки мессенджеров после значения (флажки оригинала): только для
	// строк с номером — у identityCard expand проставляет их на mobile.
	// Значение: bool литерал (для всех строк) или "{{hasTelegram}}"
	// (по данным строки, см. resolveBool).
	HasTelegram any `json:"hasTelegram"`
	HasWhatsApp any `json:"hasWhatsApp"`
}

// URL иконок мессенджеров (simple-icons CDN): внешние картинки, не base64.
// Зашиты здесь намеренно — один источник правды для kvRow и identityCard.
const (
	telegramIconURL = "https://cdn.simpleicons.org/telegram"
	whatsappIconURL = "https://cdn.simpleicons.org/whatsapp"
)

func messengerIconHTML(url, alt string) string {
	return `<img alt="` + esc(alt) + `" src="` + esc(url) + `" width="16" height="16" style="vertical-align:middle;margin-left:6px;" />`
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
	// Иконки — доверенный статический HTML из констант выше, без данных
	// строки: вставляем после значения сырьём (kvRow их не экранирует).
	var icons strings.Builder
	if resolveBool(cfg.HasTelegram, ctx) {
		icons.WriteString(messengerIconHTML(telegramIconURL, "Telegram"))
	}
	if resolveBool(cfg.HasWhatsApp, ctx) {
		icons.WriteString(messengerIconHTML(whatsappIconURL, "WhatsApp"))
	}
	return string(kvRow(ctx.Theme, cfg.Label, value, resolveValue(cfg.Href, ctx), icons.String())), nil
}

// icons — готовый HTML после значения (иконки мессенджеров из констант
// рендера, не данные строки): вставляется сырьём, в отличие от value.
func kvRow(th models.Theme, label, value, href, icons string) template.HTML {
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
	b.WriteString(icons)
	return rowHTML(th, b.String())
}
