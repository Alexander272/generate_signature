package builder

import (
	"strings"
	"testing"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// Пресет identityCard рендерится развёрнутым деревом — результат обязан
// совпадать с рендером самого развёрнутого дерева (то, что выдаёт Ungroup).
func TestIdentityCardEqualsUngrouped(t *testing.T) {
	svc := mustService(t)
	ctx := models.RenderContext{Theme: models.DefaultTheme()}

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config: map[string]any{
			"greeting": "С уважение,",
			"logo": map[string]any{
				"src":   "https://example.com/l.png",
				"href":  "https://example.com/",
				"alt":   "Л",
				"width": 200,
			},
			"base": map[string]any{
				"name":           "Пётр",
				"position":       "Директор",
				"companyName":    "ООО «Силур»",
				"phone":          "+7 (342) 270-05-99",
				"mobile":         "+7 (900) 000-00-00",
				"email":          "ivanov@sealur.ru",
				"companyWebsite": "https://sealur.ru",
			},
		},
	}

	viaPreset, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{preset}, ctx)
	if err != nil {
		t.Fatalf("preset render: %v", err)
	}

	tree, err := svc.Ungroup(preset)
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	if tree.Brick != "twoColumns" {
		t.Fatalf("ungrouped brick = %q, want twoColumns", tree.Brick)
	}
	if len(tree.Columns) != 2 || len(tree.Columns[0]) != 1 || len(tree.Columns[1]) != 7 {
		t.Fatalf("ungrouped columns = %+v, want [1, 7]", tree.Columns)
	}
	if tree.InstanceID != preset.InstanceID {
		t.Errorf("ungrouped InstanceID = %q, want %q", tree.InstanceID, preset.InstanceID)
	}

	viaTree, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{tree}, ctx)
	if err != nil {
		t.Fatalf("tree render: %v", err)
	}

	if viaPreset != viaTree {
		t.Errorf("preset and ungrouped renders differ:\npreset:\n%s\ntree:\n%s", viaPreset, viaTree)
	}
	// Должность и компания — одной строкой.
	for _, want := range []string{"Пётр", "Директор ООО «Силур»", "ivanov@sealur.ru", "https://sealur.ru", "+7 (342) 270-05-99"} {
		if !strings.Contains(viaTree, want) {
			t.Errorf("ungrouped render does not contain %q\n%s", want, viaTree)
		}
	}
}

// Группа logo (ParamGroup): значения из вложенного объекта конфига должны
// попасть в bannerRow (фиксированная ширина) развёрнутого дерева.
func TestIdentityCardLogoGroup(t *testing.T) {
	svc := mustService(t)

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config: map[string]any{
			"greeting": "С уважением,",
			"logo": map[string]any{
				"src":   "https://example.com/my-logo.png",
				"href":  "https://example.com/",
				"alt":   "Мой логотип",
				"width": 200,
			},
		},
	}

	tree, err := svc.Ungroup(preset)
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	logo := tree.Columns[0][0]
	if logo.Brick != "bannerRow" {
		t.Fatalf("logo brick = %q, want bannerRow", logo.Brick)
	}
	// DecodeConfig в bannerRow работает через JSON, числа придут float64 — сравниваем через рендер ниже.
	if logo.Config["src"] != "https://example.com/my-logo.png" || logo.Config["href"] != "https://example.com/" || logo.Config["alt"] != "Мой логотип" {
		t.Errorf("bannerRow config = %+v, want grouped logo values", logo.Config)
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{preset}, models.RenderContext{Theme: models.DefaultTheme()})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{`src="https://example.com/my-logo.png"`, `width="200"`, `alt="Мой логотип"`} {
		if !strings.Contains(out, want) {
			t.Errorf("render does not contain %q\n%s", want, out)
		}
	}
}

// bannerRow — единственный медиа-блок: без ширины картинка во всю ширину,
// с шириной — фиксированного размера (бывший logoRow).
func TestBannerRowWidthModes(t *testing.T) {
	svc := mustService(t)
	render := func(config map[string]any) string {
		out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{
			{InstanceID: "b1", Brick: "bannerRow", Enabled: true, Config: config},
		}, map[string]any{})
		if err != nil {
			t.Fatalf("preview: %v", err)
		}
		return out
	}

	full := render(map[string]any{"src": "https://example.com/banner.png", "alt": "баннер"})
	if !strings.Contains(full, `width="100%"`) {
		t.Errorf("banner without width must be full-width\n%s", full)
	}

	fixed := render(map[string]any{"src": "https://example.com/logo.png", "alt": "лого", "width": 140})
	if !strings.Contains(fixed, `width="140"`) || strings.Contains(fixed, `width="100%"`) {
		t.Errorf("banner with width must be fixed-width\n%s", fixed)
	}

	// Старого кирпича logoRow в каталоге больше нет.
	if _, ok := svc.Get("logoRow"); ok {
		t.Error("logoRow still registered, want removed (merged into bannerRow)")
	}
}

// Группа base: введённые в редакторе значения строк карточки попадают
// в превью/рендер; подписи строк — emailLabel полей.
func TestIdentityCardBaseGroupValues(t *testing.T) {
	svc := mustService(t)

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config: map[string]any{
			"greeting": "С уважением,",
			"base": map[string]any{
				"name":        "Пётр Ручной",
				"position":    "Директор по продажам",
				"companyName": "ООО «Ручная компания»",
				"phone":       "+7 (342) 270-05-99 (доб. 1234)",
				"mobile":      "+7 (900) 111-22-33",
				"email":       "petr@manual.ru",
			},
		},
	}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{preset}, map[string]any{
		"name":           "Иван Семплов",
		"position":       "Должность",
		"phone":          "+7 (999) 999-99-99",
		"mobile":         "+7 (999) 000-00-00",
		"email":          "sample@example.com",
		"companyName":    "Компания",
		"companyWebsite": "https://example.com",
	})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{
		"Пётр Ручной",
		"Директор по продажам ООО «Ручная компания»",
		// Подпись телефона — fallback expandIdentityCard: поля phone в
		// предзаполненных больше нет (остались сегменты main/ext).
		"Телефон:",
		"+7 (342) 270-05-99 (доб. 1234)",
		"Моб.тел.:",
		"+7 (900) 111-22-33",
		"petr@manual.ru",
		"mailto:petr@manual.ru",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("render does not contain manual base value %q\n%s", want, out)
		}
	}
	for _, notWant := range []string{"Иван Семплов", "+7 (999) 999-99-99", "sample@example.com", "Тел.:"} {
		if strings.Contains(out, notWant) {
			t.Errorf("render contains overridden sample %q\n%s", notWant, out)
		}
	}

	// Ungroup переносит те же значения в дерево кирпичиков.
	tree, err := svc.Ungroup(preset)
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	phoneRow := tree.Columns[1][3].Config
	if phoneRow["value"] != "+7 (342) 270-05-99 (доб. 1234)" || phoneRow["label"] != "Телефон:" {
		t.Errorf("phone kvRow config = %+v, want manual phone with fallback label", phoneRow)
	}
}

// Группа base присутствует, но заполнен только телефон: остальные строки
// (должность/компания, мобильный, email) скрыты, семплы данных не подтягиваются.
func TestIdentityCardBaseGroupHidesUnfilled(t *testing.T) {
	svc := mustService(t)

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config: map[string]any{
			"greeting": "С уважением,",
			"base": map[string]any{
				"phone": "+7 (342) 270-05-99",
			},
		},
	}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{preset}, map[string]any{
		"name":           "Иван Семплов",
		"position":       "Должность",
		"mobile":         "+7 (999) 000-00-00",
		"email":          "sample@example.com",
		"companyName":    "Компания",
		"companyWebsite": "https://example.com",
	})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{"+7 (342) 270-05-99", "Телефон:"} {
		if !strings.Contains(out, want) {
			t.Errorf("render does not contain %q\n%s", want, out)
		}
	}
	for _, notWant := range []string{"Иван Семплов", "Должность", "Компания", "+7 (999)", "sample@example.com", "Моб.тел.:", "E-Mail:"} {
		if strings.Contains(out, notWant) {
			t.Errorf("render contains unfilled base field %q\n%s", notWant, out)
		}
	}
}

// Явно очищенные поля группы (присутствуют пустыми строками) тоже скрывают
// строки — включая объединённую «должность · компания» целиком.
func TestIdentityCardBaseGroupClearedFieldsHidden(t *testing.T) {
	svc := mustService(t)

	preset := models.TemplateBlock{
		InstanceID: "id1",
		Brick:      "identityCard",
		Enabled:    true,
		Config: map[string]any{
			"base": map[string]any{
				"name":        "",
				"position":    "",
				"companyName": "",
				"phone":       "",
				"mobile":      "",
				"email":       "",
			},
		},
	}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{preset}, map[string]any{
		"name":           "Иван Семплов",
		"position":       "Должность",
		"phone":          "+7 (999) 999-99-99",
		"email":          "sample@example.com",
		"companyName":    "Компания",
		"companyWebsite": "https://example.com",
	})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, notWant := range []string{"Иван Семплов", "Должность", "Телефон:", "E-Mail:", "sample@example.com"} {
		if strings.Contains(out, notWant) {
			t.Errorf("render contains cleared base field %q\n%s", notWant, out)
		}
	}
}

// Регрессия: сайт в карточке показывается без https://, но обрезка обязана
// происходить после подстановки значения. До фикса expandIdentityCard резал
// префикс у плейсхолдера "{{companyWebsite}}" (no-op), и в превью уезжал
// полный URL. Ссылка при этом остаётся полной, а разгруппированное дерево
// рендерится одинаково с пресетом.
func TestIdentityCardWebsiteSchemeTrimmedAfterResolve(t *testing.T) {
	svc := mustService(t)

	preset := models.TemplateBlock{
		InstanceID: "id1", Brick: "identityCard", Enabled: true,
		Config: map[string]any{"base": map[string]any{
			"name":           "Пётр",
			"companyWebsite": "{{companyWebsite}}",
		}},
	}
	values := map[string]any{"companyWebsite": "https://www.sealur.ru"}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{preset}, values)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{`href="https://www.sealur.ru"`, `>www.sealur.ru</a>`} {
		if !strings.Contains(out, want) {
			t.Errorf("preview does not contain %q\n%s", want, out)
		}
	}
	if strings.Contains(out, `>https://www.sealur.ru</a>`) {
		t.Errorf("visible website text must be scheme-trimmed\n%s", out)
	}

	tree, err := svc.Ungroup(preset)
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	viaTree, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{tree}, values)
	if err != nil {
		t.Fatalf("tree preview: %v", err)
	}
	if viaTree != out {
		t.Errorf("preset and ungrouped renders differ:\npreset:\n%s\ntree:\n%s", out, viaTree)
	}

	// Литеральный адрес в конфиге: схема срезается ещё в expand — тот же итог.
	literal := models.TemplateBlock{
		InstanceID: "id2", Brick: "identityCard", Enabled: true,
		Config: map[string]any{"base": map[string]any{"companyWebsite": "https://sealur.ru"}},
	}
	out, err = svc.Preview(models.DefaultTheme(), []models.TemplateBlock{literal}, map[string]any{})
	if err != nil {
		t.Fatalf("literal preview: %v", err)
	}
	if !strings.Contains(out, `>sealur.ru</a>`) {
		t.Errorf("literal website not scheme-trimmed\n%s", out)
	}
}

// Обрезка схемы в kvRow — только для self-link (value == href в конфиге):
// произвольный текст со ссылкой не должен терять https://.
func TestKVRowSelfLinkTrimsScheme(t *testing.T) {
	svc := mustService(t)
	blocks := []models.TemplateBlock{
		{InstanceID: "1", Brick: "kvRow", Enabled: true, Config: map[string]any{
			"label": "Сайт:", "value": "{{companyWebsite}}", "href": "{{companyWebsite}}",
		}},
		{InstanceID: "2", Brick: "kvRow", Enabled: true, Config: map[string]any{
			"label": "Текст:", "value": "https://example.com", "href": "https://other.example",
		}},
		{InstanceID: "3", Brick: "kvRow", Enabled: true, Config: map[string]any{
			"label": "E-Mail:", "value": "{{email}}", "href": "mailto:{{email}}",
		}},
	}
	out, err := svc.Preview(models.DefaultTheme(), blocks, map[string]any{
		"companyWebsite": "https://www.sealur.ru",
		"email":          "a@sealur.ru",
	})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{
		`>www.sealur.ru</a>`,           // self-link: без схемы
		`>https://example.com</a>`,     // обычный kvRow: как задано
		`>a@sealur.ru</a>`,             // mailto: без обрезки
		`href="https://www.sealur.ru"`, // ссылка всегда полная
	} {
		if !strings.Contains(out, want) {
			t.Errorf("render does not contain %q\n%s", want, out)
		}
	}
}

// Флажки мессенджеров карточки: иконки по внешним URL (константы rows.go)
// появляются после мобильного — в том же порядке, что в оригинале
// (Telegram, затем WhatsApp); без флажков их нет.
func TestIdentityCardMessengerIcons(t *testing.T) {
	svc := mustService(t)

	presetWith := func(base map[string]any) models.TemplateBlock {
		return models.TemplateBlock{
			InstanceID: "id1", Brick: "identityCard", Enabled: true,
			Config: map[string]any{"base": base},
		}
	}

	out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{presetWith(map[string]any{
		"mobile":      "+7 (900) 111-22-33",
		"hasTelegram": true,
		"hasWhatsApp": true,
	})}, map[string]any{})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	for _, want := range []string{
		`src="` + telegramIconURL + `"`,
		`alt="Telegram"`,
		`src="` + whatsappIconURL + `"`,
		`alt="WhatsApp"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("render does not contain messenger icon %q\n%s", want, out)
		}
	}
	if strings.Index(out, "Telegram") > strings.Index(out, "WhatsApp") {
		t.Errorf("Telegram icon must come before WhatsApp\n%s", out)
	}
	if !strings.Contains(out, "+7 (900) 111-22-33") {
		t.Errorf("mobile number missing next to icons\n%s", out)
	}

	// Без флажков иконок нет.
	out, err = svc.Preview(models.DefaultTheme(), []models.TemplateBlock{presetWith(map[string]any{
		"mobile": "+7 (900) 111-22-33",
	})}, map[string]any{})
	if err != nil {
		t.Fatalf("preview no flags: %v", err)
	}
	if strings.Contains(out, telegramIconURL) || strings.Contains(out, whatsappIconURL) {
		t.Errorf("icons rendered without flags\n%s", out)
	}

	// Ungroup переносит флажки в kvRow дерева.
	tree, err := svc.Ungroup(presetWith(map[string]any{"mobile": "x", "hasTelegram": true}))
	if err != nil {
		t.Fatalf("Ungroup: %v", err)
	}
	mobileRow := tree.Columns[1][4].Config
	if mobileRow["hasTelegram"] != true || (mobileRow["hasWhatsApp"] != nil && mobileRow["hasWhatsApp"] != false) {
		t.Errorf("mobile kvRow config = %+v, want hasTelegram=true hasWhatsApp=false/nil", mobileRow)
	}

	// Привязка к данным строки: иконка только у тех, у кого флаг включён
	// ("некоторым это нужно, а некоторым нет").
	bound := presetWith(map[string]any{
		"mobile":      "+7 (900) 111-22-33",
		"hasTelegram": "{{hasTelegram}}",
		"hasWhatsApp": "{{hasWhatsApp}}",
	})
	cases := []struct {
		name    string
		values  map[string]any
		want    []string
		notWant []string
	}{
		{"оба флага в данных", map[string]any{"hasTelegram": true, "hasWhatsApp": "true"}, []string{telegramIconURL, whatsappIconURL}, nil},
		{"только telegram строкой из CSV", map[string]any{"hasTelegram": "1"}, []string{telegramIconURL}, []string{whatsappIconURL}},
		{"флаги выключены", map[string]any{"hasTelegram": false, "hasWhatsApp": "false"}, nil, []string{telegramIconURL, whatsappIconURL}},
		{"данных нет", map[string]any{}, nil, []string{telegramIconURL, whatsappIconURL}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := svc.Preview(models.DefaultTheme(), []models.TemplateBlock{bound}, tc.values)
			if err != nil {
				t.Fatalf("preview: %v", err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("render does not contain %q for values %+v\n%s", want, tc.values, out)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(out, notWant) {
					t.Errorf("render contains %q for values %+v, иконки не должно быть\n%s", notWant, tc.values, out)
				}
			}
		})
	}
}

func TestUngroupRejectsNonPreset(t *testing.T) {
	svc := mustService(t)
	if _, err := svc.Ungroup(models.TemplateBlock{Brick: "numberedCard", Enabled: true}); err == nil {
		t.Error("expected error ungrouping numberedCard")
	}
}

// Пустая левая колонка (нет логотипа) не должна оставлять ячейку с разделителем.
func TestTwoColumnsSkipsEmptyColumn(t *testing.T) {
	svc := mustService(t)
	ctx := models.RenderContext{
		Theme: models.DefaultTheme(),
		Values: map[string]any{
			"email":          "ivanov@sealur.ru",
			"companyLogoUrl": "",
		},
	}

	blk := models.TemplateBlock{
		InstanceID: "c1",
		Brick:      "twoColumns",
		Enabled:    true,
		Config:     map[string]any{"divider": true},
		Columns: [][]models.TemplateBlock{
			{{InstanceID: "logo", Brick: "bannerRow", Enabled: true, Config: map[string]any{"src": "{{companyLogoUrl}}", "alt": "лого", "width": 140}}},
			{{InstanceID: "mail", Brick: "kvRow", Enabled: true, Config: map[string]any{"label": "E-Mail:", "value": "{{email}}", "href": "mailto:{{email}}"}}},
		},
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{blk}, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	if !strings.Contains(out, "ivanov@sealur.ru") {
		t.Errorf("output should contain email\n%s", out)
	}
	if strings.Count(out, "border-right:3px solid") != 0 {
		t.Errorf("single remaining column must not render divider cell\n%s", out)
	}
}

// Тема контейнера каскадируется в дочерние строки, тема строки перекрывает её.
func TestContainerThemeCascade(t *testing.T) {
	svc := mustService(t)
	ctx := models.RenderContext{Theme: models.DefaultTheme()}

	accent := "#ff0000"
	link := "#00ff00"
	blk := models.TemplateBlock{
		InstanceID: "c1",
		Brick:      "twoColumns",
		Enabled:    true,
		Theme:      models.BlockTheme{AccentColor: &accent},
		Columns: [][]models.TemplateBlock{
			{
				{InstanceID: "b1", Brick: "boldRow", Enabled: true, Config: map[string]any{"text": "из контейнера"}},
				{InstanceID: "b2", Brick: "boldRow", Enabled: true, Theme: models.BlockTheme{AccentColor: &link}, Config: map[string]any{"text": "своя тема"}},
			},
		},
	}

	out, err := svc.CompileTemplate(models.DefaultTheme(), []models.TemplateBlock{blk}, ctx)
	if err != nil {
		t.Fatalf("CompileTemplate: %v", err)
	}
	if !strings.Contains(out, "color:"+accent) {
		t.Errorf("container theme did not cascade to child\n%s", out)
	}
	if !strings.Contains(out, "color:"+link) {
		t.Errorf("child theme did not override container theme\n%s", out)
	}
}
