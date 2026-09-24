import type { Block, StructureBlock } from '../types/block'
import { blockRegistry, templateVariablesFromBlocks } from '../registry/blockRegistry'

// Раскрывает блоки-пресеты в «сырую» структуру бэкенда (blocks -> cells -> atoms).
export function serializeStructure(blocks: Block[]): { blocks: StructureBlock[] } {
	const out: StructureBlock[] = []
	for (const b of blocks) {
		const preset = blockRegistry[b.type]
		if (!preset) continue
		out.push({
			id: b.id,
			type: b.type,
			layout: preset.layout,
			config: {},
			variables: b.variables ?? {},
			cells: preset.buildCells(),
			conditions: preset.conditions ?? [],
		})
	}
	return { blocks: out }
}

// Схема переменных шаблона (для маппинга CSV и генератора) по типам блоков.
export function serializeVariables(blocks: Block[]): Array<{ key: string; label: string; type: string; default: unknown }> {
	return templateVariablesFromBlocks(blocks.map(b => b.type))
}

export const emptyStructure: { blocks: StructureBlock[] } = { blocks: [] }