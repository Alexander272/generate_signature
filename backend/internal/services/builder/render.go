package builder

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Alexander272/generate_signature/backend/internal/constants"
	"github.com/Alexander272/generate_signature/backend/internal/models"
	"github.com/goccy/go-json"
)

// BrickRenderFunc рендерит один блок. renderBlocks рендерит дочерние блоки
// (для контейнеров типа twoColumns) в контексте текущего блока: с его темой
// как родительской и без обёртки в отдельную таблицу — фрагменты строк
// возвращаются как есть, чтобы контейнер мог вставить их в свои <table>.
type BrickRenderFunc func(ctx models.RenderContext, blk models.TemplateBlock, renderBlocks func(blocks []models.TemplateBlock) (string, error)) (string, error)

type BrickDefinition struct {
	Spec     BrickSpec
	Render   BrickRenderFunc
	Validate func(rawCfg map[string]any) error // опционально
}

// DecodeConfig декодирует сырой map из JSONB в типизированный конфиг кирпичика.
func DecodeConfig[T any](rawCfg map[string]any) (T, error) {
	var out T
	if len(rawCfg) == 0 {
		return out, nil
	}
	raw, err := json.Marshal(rawCfg)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

// CompileTemplate собирает итоговый HTML подписи через реестр кирпичиков.
// Не знает ни о конкретных именах блоков, ни об их внутренних конфигах.
func (r *BuilderService) CompileTemplate(baseTheme models.Theme, blocks []models.TemplateBlock, ctx models.RenderContext) (string, error) {
	resolvedBase := models.EffectiveTheme(baseTheme)
	ctx = seededContext(ctx)
	ctx.Theme = resolvedBase
	var parts []string

	for _, blk := range blocks {
		part, err := r.renderBlock(blk, resolvedBase, ctx)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(part) == "" {
			continue
		}
		// Строки (KindRow) отдают голый <tr>-фрагмент: на верхнем уровне
		// оборачиваем его в таблицу. Внутри контейнера обёртка не нужна —
		// там фрагменты вставляет сам контейнер.
		if def, ok := r.Get(blk.Brick); ok && def.Spec.Kind == KindRow {
			part = tableTag(false, "") + part + "</table>"
		}
		parts = append(parts, part)
	}

	return joinSignatureBlocks(parts, resolvedBase)
}

// Preview рендерит подпись по черновым значениям полей (например, только что
// введённым в форму) — ничего не сохраняя. Это и есть сценарий
// «предпросмотр → подтвердить → сохранить SignatureData»: после сохранения
// тот же рендер выполняется через CompileTemplate с загруженными Values.
func (r *BuilderService) Preview(baseTheme models.Theme, blocks []models.TemplateBlock, values map[string]any) (string, error) {
	return r.CompileTemplate(baseTheme, blocks, models.RenderContext{
		Theme:  baseTheme,
		Values: values,
	})
}

// renderBlock рендерит один блок в контексте родительской темы: тема блока
// накладывается на тему родителя, поэтому BlockTheme контейнера каскадно
// распространяется на его дочерние блоки.
func (r *BuilderService) renderBlock(blk models.TemplateBlock, parentTheme models.Theme, ctx models.RenderContext) (string, error) {
	if !blk.Enabled {
		return "", nil
	}

	def, ok := r.Get(blk.Brick)
	if !ok {
		return "", fmt.Errorf("блок (%s): неизвестный кирпичик %q", blk.InstanceID, blk.Brick)
	}
	if def.Render == nil {
		return "", fmt.Errorf("блок (%s): кирпичик %q не имеет функции рендера", blk.InstanceID, blk.Brick)
	}

	if def.Validate != nil {
		if err := def.Validate(blk.Config); err != nil {
			return "", fmt.Errorf("блок (%s, %s): %w", blk.InstanceID, blk.Brick, err)
		}
	}

	blockCtx := ctx
	blockCtx.Theme = models.EffectiveTheme(blk.Theme.ApplyTo(parentTheme))

	renderBlocks := func(children []models.TemplateBlock) (string, error) {
		var sb strings.Builder
		for _, child := range children {
			frag, err := r.renderBlock(child, blockCtx.Theme, blockCtx)
			if err != nil {
				return "", err
			}
			sb.WriteString(frag)
		}
		return sb.String(), nil
	}

	htmlPart, err := def.Render(blockCtx, blk, renderBlocks)
	if err != nil {
		return "", fmt.Errorf("блок (%s, %s): %w", blk.InstanceID, blk.Brick, err)
	}
	return htmlPart, nil
}

func joinSignatureBlocks(parts []string, th models.Theme) (string, error) {
	var nonEmpty []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	if len(nonEmpty) == 0 {
		return "", nil
	}

	gap := strconv.Itoa(models.EffectiveTheme(th).SpacingPx)
	var b strings.Builder
	b.WriteString(tableTag(false, ""))
	for i, part := range nonEmpty {
		if i > 0 {
			b.WriteString(`<tr><td height="`)
			b.WriteString(gap)
			b.WriteString(`" style="border:0;padding:0;font-size:1px;line-height:1px;">&nbsp;</td></tr>`)
		}
		b.WriteString(`<tr><td style="border:0;padding:0;">`)
		b.WriteString(part)
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</table>`)

	out := b.String()
	if count := len([]rune(out)); count > constants.MaxSignatureRunes {
		return "", fmt.Errorf("подпись превышает лимит %d символов (сейчас %d)", constants.MaxSignatureRunes, count)
	}
	return out, nil
}
