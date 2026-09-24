package services

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/constants"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	tmplhtml "github.com/tdewolff/minify/v2/html"
)

// varPattern — шаблон переменной {{key}} для подстановки в текст.
var varPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// RenderService рендерит двухуровневую структуру (блоки -> атомы) в TABLE-совместимый HTML
// с подстановкой переменных и применением условий видимости.
type RenderService struct{}

func NewRenderService() *RenderService {
	return &RenderService{}
}

type Render interface {
	RenderBlocks(ctx context.Context, raw json.RawMessage, values map[string]interface{}) (string, error)
}

// RenderBlocks — публичная точка входа: принимает сырой JSON структуры и значения переменных.
func (s *RenderService) RenderBlocks(ctx context.Context, raw json.RawMessage, values map[string]interface{}) (string, error) {
	var structure models.Structure
	if err := json.Unmarshal(raw, &structure); err != nil {
		return "", fmt.Errorf("invalid structure json. error: %w", err)
	}

	merged := mergeDefaults(&structure, values)

	var body strings.Builder
	for _, block := range structure.Blocks {
		if blk, err := s.renderBlock(block, merged); err != nil {
			return "", err
		} else if blk != "" {
			body.WriteString(blk)
		}
	}
	return finalizeHTML(body.String())
}

// mergeDefaults собирает дефолтные значения из variables блоков и дополняет их
// значениями текущей строки (строка имеет приоритет).
func mergeDefaults(structure *models.Structure, row map[string]interface{}) map[string]interface{} {
	values := map[string]interface{}{}
	for _, b := range structure.Blocks {
		for k, v := range b.Variables {
			values[k] = v
		}
	}
	for k, v := range row {
		values[k] = v
	}
	return values
}

// substitute заменяет {{key}} на строковое представление значения; неизвестные ключи оставляет как есть.
func substitute(text string, values map[string]interface{}) string {
	return varPattern.ReplaceAllStringFunc(text, func(match string) string {
		key := varPattern.FindStringSubmatch(match)[1]
		v, ok := values[key]
		if !ok {
			return match
		}
		return valueToString(v)
	})
}

// substituteConfig копирует конфиг, подставляя переменные во все строковые значения.
func substituteConfig(cfg map[string]interface{}, values map[string]interface{}) map[string]interface{} {
	if cfg == nil {
		return nil
	}
	out := make(map[string]interface{}, len(cfg))
	for k, v := range cfg {
		out[k] = substituteValue(v, values)
	}
	return out
}

func substituteValue(v interface{}, values map[string]interface{}) interface{} {
	switch t := v.(type) {
	case string:
		return substitute(t, values)
	case []interface{}:
		res := make([]interface{}, len(t))
		for i, item := range t {
			res[i] = substituteValue(item, values)
		}
		return res
	case map[string]interface{}:
		res := make(map[string]interface{}, len(t))
		for k, item := range t {
			res[k] = substituteValue(item, values)
		}
		return res
	default:
		return v
	}
}

// renderBlock эмитит один блок (композицию) как таблицу с ячейками.
func (s *RenderService) renderBlock(block models.Block, values map[string]interface{}) (string, error) {
	if !allConditions(block.Conditions, values) {
		return "", nil
	}

	var b strings.Builder

	tableStyle := ""
	if sp := block.Padding; sp.Top > 0 || sp.Bottom > 0 || sp.Left > 0 || sp.Right > 0 {
		tableStyle += "padding:" + paddingCSS(sp) + ";"
	}
	if sp := block.Margin; sp.Top > 0 || sp.Bottom > 0 || sp.Left > 0 || sp.Right > 0 {
		tableStyle += "margin:" + paddingCSS(sp) + ";"
	}

	b.WriteString(`<table role="presentation" cellspacing="0" cellpadding="0" style="font-size:14px;`)
	if tableStyle != "" {
		b.WriteString(tableStyle)
	}
	if w := configInt(block.Config, "width", 0); w > 0 {
		b.WriteString("width:" + fmt.Sprint(w) + "px;")
	} else {
		b.WriteString("max-width:600px;")
	}
	b.WriteString(`">`)

	switch block.Layout.Type {
	case "horizontal", "columns":
		b.WriteString(s.renderCellRow(block, values))
	default: // vertical
		if len(block.Cells) > 0 {
			b.WriteString(s.renderAtoms(block.Cells[0].Atoms, values))
		}
	}

	b.WriteString(`</table>`)
	return b.String(), nil
}

// renderCellRow — для horizontal/columns: <tr> с несколькими <td> (по одной на колонку).
func (s *RenderService) renderCellRow(block models.Block, values map[string]interface{}) string {
	cells := block.Cells
	if block.Layout.Type == "columns" && block.Layout.Columns > 0 && len(cells) > block.Layout.Columns {
		cells = cells[:block.Layout.Columns]
	}

	var b strings.Builder
	b.WriteString(`<tr>`)
	for i, cell := range cells {
		b.WriteString(s.renderTd(cell, i, block.Layout.Gap))
		b.WriteString(s.renderAtoms(cell.Atoms, values))
		b.WriteString(`</td>`)
	}
	b.WriteString(`</tr>`)
	return b.String()
}

// renderTd строит <td> колонки с учётом границ и padding.
func (s *RenderService) renderTd(cell models.Cell, index, gap int) string {
	style := "vertical-align:middle;"
	if sp := cell.Padding; sp.Top > 0 || sp.Bottom > 0 || sp.Left > 0 || sp.Right > 0 {
		style += "padding:" + paddingCSS(sp) + ";"
	}
	if index > 0 && gap > 0 {
		style += "padding-left:" + fmt.Sprint(gap) + "px;"
	}
	for _, bd := range cell.Borders {
		style += borderCSS(bd)
	}
	widthAttr := ""
	if cell.Width > 0 {
		widthAttr = ` width="` + fmt.Sprint(cell.Width) + `"`
	}
	return `<td` + widthAttr + ` style="` + style + `">`
}

// renderAtoms — каждый атом отдельной строкой, с фильтром по условиям видимости.
func (s *RenderService) renderAtoms(atoms []models.Atom, values map[string]interface{}) string {
	var b strings.Builder
	b.WriteString(`<table role="presentation" cellspacing="0" cellpadding="0" style="font-size:14px;">`)
	for _, atom := range atoms {
		if !allConditions(atom.Conditions, values) {
			continue
		}
		if atom.Type == "links" {
			// атом-источник массива ссылок: рендерит всю сетку целиком (своей строкой)
			if html := s.renderLinks(atom, substituteConfig(atom.Config, values), values); html != "" {
				b.WriteString(`<tr><td style="vertical-align:middle;">` + html + `</td></tr>`)
			}
			continue
		}
		b.WriteString(`<tr><td style="vertical-align:middle;">`)
		b.WriteString(s.renderAtom(atom, values))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</table>`)
	return b.String()
}

// renderAtom эмитит отдельный атом.
func (s *RenderService) renderAtom(atom models.Atom, values map[string]interface{}) string {
	cfg := substituteConfig(atom.Config, values)
	value := substitute(atom.Value, values)

	switch atom.Type {
	case "photo":
		return s.renderImage(value, cfg, true)
	case "image", "banner":
		return s.renderImage(value, cfg, false)
	case "logo":
		return s.renderLogo(value, cfg)
	case "contact", "email", "phone", "mobile", "website":
		return s.renderContact(atom, value, values)
	case "divider":
		return s.renderDivider(cfg)
	case "button":
		return s.renderButton(atom, value, cfg)
	case "social":
		return s.renderSocial(atom, value, cfg)
	case "messengers":
		return s.renderMessengers(atom, value, cfg, values)
	default: // name, position, department, text, disclaimer, произвольный текст
		return s.renderText(value, cfg, atom.Type == "name")
	}
}

func (s *RenderService) renderText(value string, cfg map[string]interface{}, forceBold bool) string {
	if value == "" {
		return ""
	}
	style := textStyle(configStr(cfg, "color"), configStr(cfg, "weight"), configStr(cfg, "size"))
	if forceBold && configStr(cfg, "weight") == "" {
		style += "font-weight:bold;"
	}
	return `<p style="margin:0.3em 0;` + style + `">` + html.EscapeString(value) + `</p>`
}

// renderContact — контакт с настраиваемой меткой и авто-ссылкой mailto/tel/http.
func (s *RenderService) renderContact(atom models.Atom, value string, values map[string]interface{}) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	href := classifyHref(atom.Type, value)
	label := atom.Label
	ls := ""
	if label != nil {
		if label.Bold {
			ls += "font-weight:700;"
		}
		if label.Color != "" {
			ls += "color:" + html.EscapeString(substitute(label.Color, values)) + ";"
		}
	}

	out := `<p style="margin:0.3em 0;">`
	if label != nil && label.Text != "" {
		out += `<span style="` + ls + `">` + html.EscapeString(substitute(label.Text, values)) + `</span>&nbsp;`
	}
	out += `<a href="` + href + `" style="text-decoration:none;color:#000000;">` + html.EscapeString(value) + `</a>`
	out += `</p>`
	return out
}

// classifyHref формирует href для контакта по типу атома и значению.
func classifyHref(atomType, value string) string {
	switch atomType {
	case "email":
		return "mailto:" + value
	case "phone", "mobile":
		return "tel:" + strings.ReplaceAll(value, " ", "")
	case "website":
		if strings.Contains(value, "://") {
			return value
		}
		return "https://" + strings.TrimPrefix(value, "www.")
	default: // contact — определяем по содержимому
		if strings.Contains(value, "@") {
			return "mailto:" + value
		}
		return "tel:" + strings.ReplaceAll(value, " ", "")
	}
}

func (s *RenderService) renderDivider(cfg map[string]interface{}) string {
	color := configStr(cfg, "color")
	if color == "" {
		color = "#000000"
	}
	height := configInt(cfg, "height", 1)
	style := fmt.Sprintf("border-bottom:%dpx solid %s;line-height:0;font-size:0;", height, color)
	return `<div style="` + style + `">&nbsp;</div>`
}

func (s *RenderService) renderButton(atom models.Atom, value string, cfg map[string]interface{}) string {
	text := value
	if text == "" {
		text = "Записаться"
	}
	href := configStr(cfg, "href")
	if href == "" {
		href = "#"
	}
	bg := configStr(cfg, "bgColor")
	if bg == "" {
		bg = "#4F46E5"
	}
	fg := configStr(cfg, "textColor")
	if fg == "" {
		fg = "#ffffff"
	}
	return `<div><!--[if mso]><v:roundrect xmlns:v="urn:schemas-microsoft-com:vml" href="` + href + `" style="height:40px;v-text-anchor:middle;" arcsize="10%" strokecolor="` + bg + `" fillcolor="` + bg + `"><w:anchorlock/><center><![endif]--><a href="` + href + `" style="background-color:` + bg + `;color:` + fg + `;text-decoration:none;padding:8px 20px;display:inline-block;border-radius:8px;">` + text + `</a><!--[if mso]></center></v:roundrect><![endif]--></div>`
}

func (s *RenderService) renderLogo(src string, cfg map[string]interface{}) string {
	if src == "" {
		return ""
	}
	style := "display:block;max-width:150px;height:auto;" + imgDim(configInt(cfg, "width", 0))
	alt := configStr(cfg, "alt")
	if alt == "" {
		alt = "Логотип"
	}
	img := `<img src="` + src + `" alt="` + html.EscapeString(alt) + `" style="` + style + `"/>`
	if href := configStr(cfg, "href"); href != "" {
		return `<a href="` + href + `" style="display:block;">` + img + `</a>`
	}
	return `<div style="text-align:` + configStr(cfg, "align") + `;">` + img + `</div>`
}

func (s *RenderService) renderImage(src string, cfg map[string]interface{}, round bool) string {
	if src == "" {
		return ""
	}
	alt := configStr(cfg, "alt")
	var style string
	if round {
		size := configInt(cfg, "size", 90)
		style = "display:block;width:" + fmt.Sprint(size) + "px;height:" + fmt.Sprint(size) + "px;object-fit:cover;border-radius:50%;"
	} else {
		if configStr(cfg, "width") == "full" {
			style = "display:block;width:100%;height:auto;"
		} else {
			style = "display:block;max-width:600px;height:auto;" + imgDim(configInt(cfg, "size", 0))
		}
	}
	img := `<img src="` + src + `" alt="` + html.EscapeString(alt) + `" style="` + style + `"/>`
	if href := configStr(cfg, "href"); href != "" {
		return `<a href="` + href + `">` + img + `</a>`
	}
	return `<div style="text-align:` + configStr(cfg, "align") + `;">` + img + `</div>`
}

func (s *RenderService) renderSocial(atom models.Atom, value string, cfg map[string]interface{}) string {
	network := value
	href := configStr(cfg, "href")
	if href == "" {
		href = "#"
	}
	label := configStr(cfg, "label")
	if label == "" {
		label = network
	}
	switch strings.ToLower(network) {
	case "telegram", "tg":
		return `<a href="` + href + `"><img src="` + printIcon("telegram") + `" alt="` + label + `" style="display:inline-block;width:22px;height:22px;"/></a>`
	case "whatsapp", "wa":
		return `<a href="` + href + `"><img src="` + printIcon("whatsapp") + `" alt="` + label + `" style="display:inline-block;width:22px;height:22px;"/></a>`
	default:
		return `<a href="` + href + `" style="text-decoration:none;color:#000000;">` + label + `</a>`
	}
}

// renderMessengers — мобильный телефон + иконки мессенджеров.
// Если номер пуст — элемент целиком скрывается; каждая иконка показывается по своему флагу.
func (s *RenderService) renderMessengers(atom models.Atom, value string, cfg map[string]interface{}, values map[string]interface{}) string {
	mobile := strings.TrimSpace(value)
	if mobile == "" {
		return ""
	}

	var parts []string
	if configBool(cfg, "showTelegram") {
		parts = append(parts, `<a href="https://t.me/`+configStr(cfg, "telegramLink")+`" title="Telegram"><img src="`+printIcon("telegram")+`" alt="Telegram" style="display:inline-block;width:22px;height:22px;vertical-align:middle;"/></a>`)
	}
	if configBool(cfg, "showWhatsApp") {
		parts = append(parts, `<a href="`+getWhatsAppHref(cfg, mobile)+`" title="WhatsApp"><img src="`+printIcon("whatsapp")+`" alt="WhatsApp" style="display:inline-block;width:22px;height:22px;vertical-align:middle;"/></a>`)
	}

	out := `<p style="margin:0.3em 0;">`
	if atom.Label != nil && atom.Label.Text != "" {
		ls := ""
		if atom.Label.Bold {
			ls += "font-weight:700;"
		}
		if atom.Label.Color != "" {
			ls += "color:" + html.EscapeString(substitute(atom.Label.Color, values)) + ";"
		}
		out += `<span style="` + ls + `">` + html.EscapeString(substitute(atom.Label.Text, values)) + `</span>&nbsp;`
	}
	out += `<a href="tel:` + mobile + `" style="text-decoration:none;color:#000000;">` + html.EscapeString(mobile) + `</a>`
	if len(parts) > 0 {
		sep := `<span style="padding:0 4px;">&nbsp;</span>`
		out += sep + strings.Join(parts, `<span style="padding:0 3px;">&nbsp;</span>`)
	}
	out += `</p>`
	return out
}

func getWhatsAppHref(cfg map[string]interface{}, mobile string) string {
	if v := configStr(cfg, "whatsappLink"); v != "" {
		return v
	}
	return "https://wa.me/" + strings.ReplaceAll(mobile, "+", "")
}

// renderLinks — сетка ссылок из переменной-массива [{label, link}].
func (s *RenderService) renderLinks(atom models.Atom, cfg map[string]interface{}, values map[string]interface{}) string {
	if atom.Value == "" {
		return ""
	}
	raw, ok := values[atom.Value]
	if !ok || raw == nil {
		return ""
	}

	items := toLinkItems(raw)
	if len(items) == 0 {
		return ""
	}

	columns := configInt(cfg, "columns", 2)
	if columns < 1 {
		columns = 1
	}
	color := configStr(cfg, "color")
	if color == "" {
		color = "#000000"
	}
	bg := configStr(cfg, "bgColor")
	if bg == "" {
		bg = "#f2f6ff"
	}

	var b strings.Builder
	b.WriteString(`<table role="presentation" cellspacing="0" cellpadding="0" width="100%" style="font-size:14px;background-color:` + bg + `;border-collapse:separate;">`)
	for i := 0; i < len(items); i += columns {
		b.WriteString(`<tr>`)
		for col := 0; col < columns; col++ {
			idx := i + col
			if idx >= len(items) {
				b.WriteString(`<td width="` + fmt.Sprint(int(100/columns)) + `%"></td>`)
				continue
			}
			item := items[idx]
			b.WriteString(`<td width="` + fmt.Sprint(int(100/columns)) + `%" style="padding:4px 8px;">`)
			b.WriteString(`<a href="` + html.EscapeString(item.Link) + `" style="color:` + color + `;text-decoration:none;">` + html.EscapeString(item.Label) + `</a>`)
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</table>`)
	return b.String()
}

type linkItem struct {
	Label string
	Link  string
}

func toLinkItems(raw interface{}) []linkItem {
	items := make([]linkItem, 0)
	switch list := raw.(type) {
	case []interface{}:
		for _, el := range list {
			m, ok := el.(map[string]interface{})
			if !ok {
				continue
			}
			item := linkItem{}
			if v, ok := m["label"].(string); ok {
				item.Label = v
			}
			if v, ok := m["link"].(string); ok {
				item.Link = v
			}
			if item.Label == "" && item.Link == "" {
				continue
			}
			items = append(items, item)
		}
	case []map[string]interface{}:
		for _, m := range list {
			item := linkItem{}
			if v, ok := m["label"].(string); ok {
				item.Label = v
			}
			if v, ok := m["link"].(string); ok {
				item.Link = v
			}
			if item.Label == "" && item.Link == "" {
				continue
			}
			items = append(items, item)
		}
	}
	return items
}

// --- helpers ---

func paddingCSS(sp models.Spacing) string {
	return fmt.Sprintf("%dpx %dpx %dpx %dpx", sp.Top, sp.Right, sp.Bottom, sp.Left)
}

func borderCSS(bd models.Border) string {
	if bd.Width <= 0 {
		return ""
	}
	color := bd.Color
	if color == "" {
		color = "#000000"
	}
	switch bd.Side {
	case "left":
		return "border-left:" + fmt.Sprint(bd.Width) + "px solid " + color + ";"
	case "right":
		return "border-right:" + fmt.Sprint(bd.Width) + "px solid " + color + ";"
	default:
		return ""
	}
}

func textStyle(color, weight, size string) string {
	s := ""
	if color != "" {
		s += "color:" + color + ";"
	}
	if weight != "" {
		s += "font-weight:" + weight + ";"
	}
	if size != "" {
		s += "font-size:" + size + ";"
	}
	return s
}

func imgDim(width int) string {
	if width <= 0 {
		return ""
	}
	return "width:" + fmt.Sprint(width) + "px;"
}

// printIcon возвращает base64-иконку мессенджера по имени.
func printIcon(name string) string {
	switch name {
	case "whatsapp":
		return constants.WhatsAppIcon
	case "telegram":
		return constants.TelegramIcon
	default:
		return ""
	}
}

func configStr(cfg map[string]interface{}, key string) string {
	if cfg == nil {
		return ""
	}
	switch v := cfg[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case json.Number:
		return v.String()
	}
	return ""
}

func configInt(cfg map[string]interface{}, key string, def int) int {
	if cfg == nil {
		return def
	}
	switch v := cfg[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

// configBool читает булев флаг из конфига (bool либо строка "true"/"false"/"1"/"0").
func configBool(cfg map[string]interface{}, key string) bool {
	if cfg == nil {
		return false
	}
	switch v := cfg[key].(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true") || strings.TrimSpace(v) == "1"
	default:
		return false
	}
}

func finalizeHTML(body string) (string, error) {
	full := `<!DOCTYPE html><html lang="ru">` + "\n" +
		`<head>
<meta http-equiv="content-type" content="text/html; charset=UTF-8">
<meta content="width=device-width, initial-scale=1" name="viewport">
<meta name="x-apple-disable-message-reformatting">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<meta content="telephone=no" name="format-detection">
<title>Подпись</title>
</head>` + "\n" +
		`<body style="margin:0;padding:20px;"><table role="presentation" cellspacing="0" cellpadding="0" style="border-collapse:collapse;border-spacing:0;font-size:14px;max-width:600px;">
` + body +
		`</table></body></html>`

	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.Add("text/html", &tmplhtml.Minifier{KeepSpecialComments: true})

	out, err := m.String("text/html", full)
	if err != nil {
		return "", fmt.Errorf("failed to minify html. error: %w", err)
	}
	return out, nil
}