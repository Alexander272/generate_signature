import type { TemplateBlock } from '@/features/templates/types/template'
import type { BrickSpec } from '@/features/templates/types/brick'

// Чистые операции над деревом блоков шаблона (формат бэка: дерево — только
// через columns контейнеров вида twoColumns, каждая колонка — список).
// Все функции иммутабельны: на входе текущий draft, на выходе новый массив.

export interface BlockTarget {
	parentInstanceId?: string
	columnIndex?: number
}

export interface RemovedBlock {
	block: TemplateBlock
	target: BlockTarget
	index: number
}

const mapList = (
	list: TemplateBlock[],
	id: string,
	update: (block: TemplateBlock) => TemplateBlock,
): TemplateBlock[] =>
	list.map(block => {
		if (block.instanceId === id) return update(block)
		if (!block.columns) return block
		return {
			...block,
			columns: block.columns.map(col => mapList(col, id, update)),
		}
	})

/** Блок по instanceId в любом месте дерева. */
export function findBlock(blocks: TemplateBlock[], id: string): TemplateBlock | undefined {
	for (const block of blocks) {
		if (block.instanceId === id) return block
		for (const col of block.columns ?? []) {
			const found = findBlock(col, id)
			if (found) return found
		}
	}
	return undefined
}

/** Цепочка предков выбранного блока, включая сам блок последним (для breadcrumbs). */
export function findBlockPath(blocks: TemplateBlock[], id: string): TemplateBlock[] {
	for (const block of blocks) {
		if (block.instanceId === id) return [block]
		for (const col of block.columns ?? []) {
			const sub = findBlockPath(col, id)
			if (sub.length) return [block, ...sub]
		}
	}
	return []
}

/** Применить update к блоку по id, вернув новое дерево. */
export function updateBlock(
	blocks: TemplateBlock[],
	id: string,
	update: (block: TemplateBlock) => TemplateBlock,
): TemplateBlock[] {
	return mapList(blocks, id, update)
}

/** Вставить блок в корень или в колонку родителя (в конец колонки). */
export function insertBlock(blocks: TemplateBlock[], block: TemplateBlock, target: BlockTarget = {}): TemplateBlock[] {
	if (!target.parentInstanceId) return [...blocks, block]
	const columnIndex = target.columnIndex ?? 0
	return mapList(blocks, target.parentInstanceId, parent => {
		const columns = (parent.columns ?? []).map(col => [...col])
		while (columns.length <= columnIndex) columns.push([])
		columns[columnIndex] = [...columns[columnIndex], block]
		return { ...parent, columns }
	})
}

/** Вернуть блок на прежнее место (для undo удаления). */
export function restoreBlock(blocks: TemplateBlock[], removed: RemovedBlock): TemplateBlock[] {
	const { block, target, index } = removed
	if (!target.parentInstanceId) {
		const next = [...blocks]
		next.splice(Math.min(index, next.length), 0, block)
		return next
	}
	const columnIndex = target.columnIndex ?? 0
	return mapList(blocks, target.parentInstanceId, parent => {
		const columns = (parent.columns ?? []).map((col, i) => {
			if (i !== columnIndex) return col
			const next = [...col]
			next.splice(Math.min(index, next.length), 0, block)
			return next
		})
		return { ...parent, columns }
	})
}

const removeFromList = (
	list: TemplateBlock[],
	id: string,
	target: BlockTarget,
): { list: TemplateBlock[]; removed?: RemovedBlock } => {
	const index = list.findIndex(block => block.instanceId === id)
	if (index >= 0) {
		const next = [...list]
		const [block] = next.splice(index, 1)
		return { list: next, removed: { block, target, index } }
	}
	for (let i = 0; i < list.length; i++) {
		const block = list[i]
		if (!block.columns) continue
		for (let colIndex = 0; colIndex < block.columns.length; colIndex++) {
			const result = removeFromList(block.columns[colIndex], id, {
				parentInstanceId: block.instanceId,
				columnIndex: colIndex,
			})
			if (result.removed) {
				const columns = block.columns.map((col, ci) => (ci === colIndex ? result.list : col))
				const next = [...list]
				next[i] = { ...block, columns }
				return { list: next, removed: result.removed }
			}
		}
	}
	return { list }
}

/** Удалить блок по id; возвращает новое дерево и снимок удалённого для undo. */
export function removeBlock(blocks: TemplateBlock[], id: string): { blocks: TemplateBlock[]; removed?: RemovedBlock } {
	const { list, removed } = removeFromList(blocks, id, {})
	return { blocks: list, removed }
}

const moveInList = (list: TemplateBlock[], id: string, dir: -1 | 1): { list: TemplateBlock[]; moved: boolean } => {
	const index = list.findIndex(block => block.instanceId === id)
	if (index >= 0) {
		const target = index + dir
		if (target < 0 || target >= list.length) return { list, moved: false }
		const next = [...list]
		;[next[index], next[target]] = [next[target], next[index]]
		return { list: next, moved: true }
	}
	for (let i = 0; i < list.length; i++) {
		const block = list[i]
		if (!block.columns) continue
		let moved = false
		const columns = block.columns.map(col => {
			const result = moveInList(col, id, dir)
			if (result.moved) moved = true
			return result.list
		})
		if (moved) {
			const next = [...list]
			next[i] = { ...block, columns }
			return { list: next, moved: true }
		}
	}
	return { list, moved: false }
}

/** Переместить блок на одну позицию вверх/вниз в пределах своего списка (корень или колонка). */
export function moveBlock(blocks: TemplateBlock[], id: string, dir: -1 | 1): TemplateBlock[] {
	return moveInList(blocks, id, dir).list
}

const SUMMARY_KEYS = ['title', 'text', 'greeting', 'label', 'href'] as const

/**
 * Однострочная сумма блока для дерева (аналог sum() из макета): первое
 * непустое текстовое поле конфига либо счётчик элементов. Форматную строку
 * в каталог бэка пока не заводим — эвристика покрывает текущие кирпичики.
 */
export function blockSummary(block: TemplateBlock, spec?: BrickSpec): string {
	const config = block.config ?? {}
	for (const key of SUMMARY_KEYS) {
		const value = config[key]
		if (typeof value === 'string' && value.trim()) return value.trim().slice(0, 60)
	}
	const items = (config.items ?? config.buttons) as unknown
	if (Array.isArray(items)) return `элементов: ${items.length}`
	if (Array.isArray(block.columns)) {
		const parts = block.columns.reduce((sum, col) => sum + col.length, 0)
		return `частей: ${parts}`
	}
	if (typeof config.src === 'string' && config.src.trim()) return 'картинка'
	if (typeof config.width === 'number') return `${config.width} px`
	return spec?.description ?? ''
}
