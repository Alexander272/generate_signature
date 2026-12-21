package builder

import (
	"html"
	"html/template"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// Безопасность и базовые HTML-хелперы
func esc(s string) string { return html.EscapeString(s) }

func isWeb(u string) bool {
	low := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "http://")
}

func isSafeLink(u string) bool {
	low := strings.ToLower(strings.TrimSpace(u))
	return isWeb(low) || strings.HasPrefix(low, "mailto:") || strings.HasPrefix(low, "tel:")
}

// tableTag — единая точка открытия таблиц с почтовыми предохранителями.
func tableTag(fullWidth bool, extraStyle string) string {
	var b strings.Builder
	b.WriteString(`<table`)
	if fullWidth {
		b.WriteString(` width="100%"`)
	}
	b.WriteString(` cellspacing="0" cellpadding="0" border="0" style="border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;`)
	if extraStyle != "" {
		b.WriteString(extraStyle)
		if !strings.HasSuffix(extraStyle, ";") {
			b.WriteByte(';')
		}
	}
	b.WriteString(`">`)
	return b.String()
}

// rowHTML — базовая строка таблицы, берущая шрифт и цвет текста из Theme.
func rowHTML(th models.Theme, inner string) template.HTML {
	th = models.EffectiveTheme(th)
	var b strings.Builder
	b.WriteString(`<tr><td style="border:0;padding:0 0 4px 0;font-family:`)
	b.WriteString(esc(th.FontStack))
	b.WriteString(`;font-size:13px;line-height:18px;color:`)
	b.WriteString(esc(th.TextColor))
	b.WriteString(`;">`)
	b.WriteString(inner)
	b.WriteString(`</td></tr>`)
	return template.HTML(b.String())
}

func imageBox(src, href, alt string, width int) template.HTML {
	if !isWeb(src) || width <= 0 {
		return ""
	}
	w := strconv.Itoa(width)
	var b strings.Builder
	safeHref := strings.TrimSpace(href)
	hasLink := safeHref != "" && isWeb(safeHref)

	if hasLink {
		b.WriteString(`<a href="`)
		b.WriteString(esc(safeHref))
		b.WriteString(`" style="text-decoration:none;border:0;">`)
	}
	b.WriteString(`<img src="`)
	b.WriteString(esc(strings.TrimSpace(src)))
	b.WriteString(`" width="`)
	b.WriteString(w)
	b.WriteString(`" alt="`)
	b.WriteString(esc(alt))
	b.WriteString(`" style="display:block;width:`)
	b.WriteString(w)
	b.WriteString(`px;max-width:`)
	b.WriteString(w)
	b.WriteString(`px;height:auto;border:0;">`)
	if hasLink {
		b.WriteString(`</a>`)
	}
	return template.HTML(b.String())
}
