package builder

import (
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// identityCardDef — готовый блок «Карточка сотрудника» (режим LevelSimple).
// Это пресет: рендер разворачивает его в дерево twoColumns (см.
// expandIdentityCard), а в конструкторе тот же блок можно разгруппировать
// (Ungroup) в кирпичики с сохранением всех привязок.
// Цвета и отступы берутся из BlockTheme блока, а не из параметров.
func identityCardDef() BrickDefinition {
	return BrickDefinition{
		Spec: BrickSpec{
			Name:        "identityCard",
			Title:       "Карточка сотрудника",
			Description: "Логотип слева, приветствие, имя и контакты справа.",
			Category:    "blocks",
			Kind:        KindStandaloneBlock,
			Level:       LevelSimple,
			Params: []ParamSpec{
				{Name: "title", Label: "Имя / заголовок", Type: ParamString, AllowFieldRef: true, Placeholder: "Иван Иванов"},
				{Name: "greeting", Label: "Приветствие", Type: ParamString, AllowFieldRef: true, Placeholder: "С уважением,"},
				{Name: "logoWidth", Label: "Ширина логотипа (px)", Type: ParamInt, Default: 140},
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
//	| logoRow                 | mutedRow (приветствие)
//	|                         | boldRow (имя)
//	|                         | textRow (компания)
//	|                         | kvRow E-Mail, kvRow Сайт
//
// Привязки к данным записываются легаси-expr-ами на поля контекста
// (".E.Email" и т.п., см. legacyExprs в fieldref.go) и разрешаются
// resolveValue при рендере из RenderContext.Values, поэтому развёрнутое
// дерево ведёт себя одинаково на любой строке данных. Тема, Enabled и
// InstanceID исходного блока сохраняются у контейнера.
func expandIdentityCard(blk models.TemplateBlock) (models.TemplateBlock, error) {
	cfg, err := DecodeConfig[models.SideCardConfig](blk.Config)
	if err != nil {
		return models.TemplateBlock{}, err
	}

	logoW := cfg.LogoWidth
	if logoW <= 0 {
		logoW = 140
	}
	greeting := cfg.Greeting
	if greeting == "" {
		greeting = "С уважением,"
	}
	title := cfg.Title
	if title == "" {
		title = ".Block.Title"
	}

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
				child("-logo", "logoRow", map[string]any{
					"src":   ".Company.LogoURL",
					"href":  ".Company.Website",
					"alt":   ".Company.Name",
					"width": logoW,
				}),
			},
			{
				child("-greeting", "mutedRow", map[string]any{"text": greeting}),
				child("-title", "boldRow", map[string]any{"text": title}),
				child("-company", "textRow", map[string]any{"text": ".Company.Name"}),
				child("-email", "kvRow", map[string]any{
					"label": "E-Mail:",
					"value": ".E.Email",
					"href":  "mailto:.E.Email",
				}),
				child("-website", "kvRow", map[string]any{
					"label": "Сайт:",
					"value": ".Company.Website",
					"href":  ".Company.Website",
				}),
			},
		},
	}, nil
}
