package builder

import (
	"fmt"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// defaultLogoWidth — ширина логотипа, если в конфиге она не задана.
const defaultLogoWidth = 140

// identityCardDef — готовый блок «Карточка сотрудника» (режим LevelSimple).
// Это пресет: рендер разворачивает его в дерево twoColumns (см.
// expandIdentityCard), а в конструкторе тот же блок можно разгруппировать
// (Ungroup) в кирпичики с сохранением всех привязок.
// Цвета и отступы берутся из BlockTheme блока, а не из параметров.
func identityCardDef() BrickDefinition {
	// Группа «Логотип»: в конфиге — один вложенный объект logo:{src,href,alt,width}
	// (см. models.LogoConfig), поля те же, что у bannerRow (width — фиксированная ширина).
	logoFields := []ParamSpec{
		{Name: "src", Label: "URL логотипа", Type: ParamFieldRef, Default: "{{companyLogoUrl}}", Placeholder: "https://cloud.sealur.ru/index.php/s/jGrNdH68tcQqdHW/download"},
		{Name: "href", Label: "Ссылка на сайт", Type: ParamFieldRef, AllowFieldRef: true, Default: "{{companyWebsite}}", Placeholder: "https://sealur.ru/"},
		{Name: "alt", Label: "Альтернативный текст", Type: ParamString, AllowFieldRef: true,
			Help: "Показывается когда не получилось загрузить картинку", Default: "{{companyWebsite}}", Placeholder: "Силур лого"},
	}

	baseFields := []ParamSpec{
		{Name: "name", Label: "ФИО сотрудника", Type: ParamString, AllowFieldRef: true, Default: "{{name}}", Placeholder: "Иван Иванов"},
		{Name: "position", Label: "Должность", Type: ParamString, AllowFieldRef: true, Default: "{{position}}", Placeholder: "Ваша должность"},
		{Name: "companyName", Label: "Компания", Type: ParamString, AllowFieldRef: true, Default: "{{companyName}}", Placeholder: "ООО «Силур»"},
		{
			// Сегментный телефон: основной номер предзаполнен маской, добавочный
			// необязателен — группа «(доб. …)» выпадает из сборки, пока пуста.
			Name: "phone", Label: "Рабочий телефон", Type: ParamString,
			Template: "{main} (доб. {ext})",
			Segments: []ParamSegmentSpec{
				{Name: "main", Label: "Телефон", Default: "+7 (342) 270-05-99", Mask: "+7 (000) 000-00-00", Flex: 1},
				{Name: "ext", Label: "Добавочный", AllowFieldRef: true, Default: "{{ext}}", Placeholder: "123", Mask: "000[000]", Flex: 1},
			},
		},
		{Name: "mobile", Label: "Мобильный телефон", Type: ParamString, AllowFieldRef: true, Default: "{{mobile}}",
			Mask: "+7 (000) 000-00-00", Placeholder: "+7 (___) ___-__-__"},
		// Флажки мессенджеров у мобильного (как в оригинальной программе):
		// иконки по внешним URL из rows.go, после номера — в expand на kvRow.
		// По умолчанию привязаны к полю данных строки: иконка только у тех
		// сотрудников, у кого в данных hasTelegram/hasWhatsApp включён;
		// свитч в редакторе ставит литерал для всех строк шаблона.
		{Name: "hasTelegram", Label: "Telegram", Type: ParamBool, AllowFieldRef: true, Default: "{{hasTelegram}}"},
		{Name: "hasWhatsApp", Label: "WhatsApp", Type: ParamBool, AllowFieldRef: true, Default: "{{hasWhatsApp}}"},
		{
			// Сегментная почта: пользователь вписывает только ящик, домен
			// предзаполнен, но его можно менять в своём сегменте.
			Name: "email", Label: "Электронная почта", Type: ParamString,
			Template: "{local}@{domain}",
			Segments: []ParamSegmentSpec{
				{Name: "local", Label: "Ящик", AllowFieldRef: true, Default: "{{local}}", Placeholder: "test", Flex: 1},
				{Name: "domain", Label: "Домен", Default: "sealur.ru", Flex: 1},
			},
		},
		{Name: "companyWebsite", Label: "Сайт", Type: ParamString, Default: "{{companyWebsite}}"},
	}

	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "identityCard",
			Title:       "Карточка сотрудника",
			Description: "Логотип слева, приветствие, имя и контакты справа.",
			Category:    "blocks",
			Kind:        KindStandaloneBlock,
			Level:       LevelSimple,
			// Тема каскадируется в развёрнутое дерево (twoColumns + строки):
			// разделитель/шаг колонок, акцент имени и подписей, текст, ссылка.
			ThemeFields: []string{"accentColor", "dividerColor", "textColor", "linkColor", "spacingPx", "fontStack"},
			Params: []ParamSpec{
				{Name: "logo", Label: "Логотип", Type: ParamGroup, Fields: logoFields},
				{Name: "greeting", Label: "Строка приветствия", Type: ParamString, Default: "С уважением,", Placeholder: "С уважением,"},
				{Name: "base", Label: "Основная информация", Type: ParamGroup, Fields: baseFields},
			},
		},
		Render: renderIdentityCard,
	}
}

func renderIdentityCard(ctx models.RenderContext, blk models.TemplateBlock, renderBlocks func([]models.TemplateBlock) (string, error)) (string, error) {
	tree, err := expandIdentityCard(blk)
	if err != nil {
		return "", err
	}
	return renderBlocks([]models.TemplateBlock{tree})
}

// Ungroup разворачивает готовый блок в дерево кирпичиков для режима
// «Конструктор». Сейчас разгруппировывается только identityCard; блоки без
// пресета-дерева вернуть с ошибкой.
func (r *BuilderService) Ungroup(blk models.TemplateBlock) (models.TemplateBlock, error) {
	switch blk.Brick {
	case "identityCard":
		return expandIdentityCard(blk)
	default:
		return models.TemplateBlock{}, fmt.Errorf("кирпичик %q нельзя разгруппировать: нет пресета-дерева", blk.Brick)
	}
}

// expandIdentityCard превращает конфиг готового блока в контейнер twoColumns:
//
//	| bannerRow (логотип)     | textRow (приветствие)
//	|                         | boldRow (ФИО)
//	|                         | textRow (должность и компания в одной строке)
//	|                         | kvRow Телефон, Мобильный (пустые скрываются)
//	|                         | kvRow E-Mail, kvRow Сайт
//
// Источник правды — конфиг блока: пустое поле означает «строки нет»,
// значения по умолчанию задаёт ParamSpec. Плейсхолдеры вида {{name}}
// разрешает resolveValue при рендере из RenderContext.Values, поэтому
// развёрнутое дерево ведёт себя одинаково на любой строке данных.
// Тема, Enabled и InstanceID исходного блока сохраняются у контейнера.
func expandIdentityCard(blk models.TemplateBlock) (models.TemplateBlock, error) {
	cfg, err := DecodeConfig[models.SideCardConfig](blk.Config)
	if err != nil {
		return models.TemplateBlock{}, err
	}

	logoW := cfg.Logo.Width
	if logoW <= 0 {
		logoW = defaultLogoWidth
	}

	base := cfg.Base

	greeting := cfg.Greeting
	if greeting == "" {
		greeting = "С уважением,"
	}

	emailHref := ""
	if base.Email != "" {
		emailHref = base.Email
		if !strings.HasPrefix(emailHref, "mailto:") {
			emailHref = "mailto:" + emailHref
		}
	}

	// Объединённая строка «должность компания»: пробел ставится только
	// между непустыми частями.
	positionCompanyParts := make([]string, 0, 2)
	if base.Position != "" {
		positionCompanyParts = append(positionCompanyParts, base.Position)
	}
	if base.CompanyName != "" {
		positionCompanyParts = append(positionCompanyParts, base.CompanyName)
	}
	positionCompany := strings.Join(positionCompanyParts, " ")

	child := func(suffix, brick string, config map[string]any) models.TemplateBlock {
		id := suffix
		if blk.InstanceID != "" {
			id = blk.InstanceID + suffix
		}
		return models.TemplateBlock{
			InstanceID: id,
			Brick:      brick,
			Enabled:    true,
			Config:     config,
		}
	}

	return models.TemplateBlock{
		InstanceID: blk.InstanceID,
		Brick:      "twoColumns",
		Enabled:    blk.Enabled,
		Theme:      blk.Theme,
		Config:     map[string]any{"divider": true},
		Columns: [][]models.TemplateBlock{
			{
				child("-logo", "bannerRow", map[string]any{
					"src":   cfg.Logo.Src,
					"href":  cfg.Logo.Href,
					"alt":   cfg.Logo.Alt,
					"width": logoW,
				}),
			},
			{
				child("-greeting", "textRow", map[string]any{"text": greeting}),
				child("-name", "boldRow", map[string]any{"text": base.Name}),
				child("-position-company", "textRow", map[string]any{"text": positionCompany}),
				// Подписи строк — короткие emailLabel полей данных (label в форме длинный).
				child("-phone", "kvRow", map[string]any{"label": emailLabelFor("phone", "Телефон:"), "value": base.Phone}),
				child("-mobile", "kvRow", map[string]any{
					"label": emailLabelFor("mobile", "Мобильный:"), "value": base.Mobile,
					"hasTelegram": base.HasTelegram, "hasWhatsApp": base.HasWhatsApp,
				}),
				child("-email", "kvRow", map[string]any{
					"label": emailLabelFor("email", "E-Mail:"),
					"value": base.Email,
					"href":  emailHref,
				}),
				child("-website", "kvRow", map[string]any{
					"label": emailLabelFor("companyWebsite", "Сайт:"),
					"value": base.CompanyWebsite,
					"href":  base.CompanyWebsite,
				}),
			},
		},
	}, nil
}
