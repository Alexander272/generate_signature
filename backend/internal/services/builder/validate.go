package builder

import (
	"fmt"

	"github.com/Alexander272/generate_signature/backend/internal/models"
)

// ValidateTemplate проверяет дерево блоков перед сохранением шаблона:
// каждый кирпичик должен существовать в реестре, Columns допустимы только
// у контейнеров, InstanceID не должны повторяться. Ошибки рендера от этого
// не исчезают (конфиги всё равно проверяются при сборке), но битый шаблон
// пользователь больше не сможет случайно сохранить.
func (r *BuilderService) ValidateTemplate(blocks []models.TemplateBlock) error {
	seen := map[string]bool{}
	for i, blk := range blocks {
		if err := r.validateBlock(blk, seen); err != nil {
			return fmt.Errorf("блок #%d (%s): %w", i, blk.InstanceID, err)
		}
	}
	return nil
}

func (r *BuilderService) validateBlock(blk models.TemplateBlock, seen map[string]bool) error {
	def, ok := r.Get(blk.Brick)
	if !ok {
		return fmt.Errorf("неизвестный кирпичик %q", blk.Brick)
	}

	if blk.InstanceID != "" {
		if seen[blk.InstanceID] {
			return fmt.Errorf("дублирующийся instanceId %q", blk.InstanceID)
		}
		seen[blk.InstanceID] = true
	}

	if def.Validate != nil {
		if err := def.Validate(blk.Config); err != nil {
			return err
		}
	}

	if len(blk.Columns) > 0 && def.Spec.Kind != KindStandaloneBlock {
		return fmt.Errorf("кирпичик %q не является контейнером, но содержит columns", blk.Brick)
	}
	for _, col := range blk.Columns {
		for _, child := range col {
			if err := r.validateBlock(child, seen); err != nil {
				return err
			}
		}
	}
	return nil
}
