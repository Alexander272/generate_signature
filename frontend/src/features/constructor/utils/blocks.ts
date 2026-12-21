import type { BrickSpec, FieldSpec, ParamSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'

export const uid = (): string =>
	typeof crypto !== 'undefined' && 'randomUUID' in crypto
		? crypto.randomUUID()
		: `b-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`

const defaultItem = (spec: ParamSpec): Record<string, unknown> => {
	const item: Record<string, unknown> = {}
	for (const field of spec.itemFields ?? []) {
		item[field.name] = typeof field.default === 'string' ? field.default : ''
	}
	return item
}

/** Блок с дефолтным конфигом из спецификации кирпичика. */
export function createBlock(spec: BrickSpec): TemplateBlock {
	const config: Record<string, unknown> = {}
	for (const param of spec.params) {
		if (param.type === 'items') {
			config[param.name] = [defaultItem(param)]
		} else if (param.default !== undefined) {
			config[param.name] = param.default
		}
	}

	const block: TemplateBlock = {
		instanceId: uid(),
		brick: spec.name,
		enabled: true,
		config,
	}
	if (spec.name === 'twoColumns') {
		block.columns = [[], []]
	}
	return block
}

/** Все блоки дерева (включая вложенные в колонки), по порядку обхода. */
export function flattenBlocks(blocks: TemplateBlock[]): TemplateBlock[] {
	const out: TemplateBlock[] = []
	const walk = (list: TemplateBlock[]) => {
		for (const block of list) {
			out.push(block)
			for (const col of block.columns ?? []) walk(col)
		}
	}
	walk(blocks)
	return out
}

const PLACEHOLDER_RE = /\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}/g

/** Ключи полей из плейсхолдеров {{key}} в конфигах (для пикера привязок). */
export function collectUsedFieldKeys(blocks: TemplateBlock[]): string[] {
	const keys: string[] = []
	const seen = new Set<string>()
	const walkValue = (value: unknown) => {
		if (typeof value === 'string') {
			for (const match of value.matchAll(PLACEHOLDER_RE)) {
				const key = match[1]
				if (!seen.has(key)) {
					seen.add(key)
					keys.push(key)
				}
			}
		} else if (Array.isArray(value)) {
			value.forEach(walkValue)
		} else if (value && typeof value === 'object') {
			Object.values(value).forEach(walkValue)
		}
	}
	for (const block of flattenBlocks(blocks)) walkValue(block.config)
	return keys
}

// Демо-значения полей для предпросмотра в конструкторе.
const SAMPLES: Record<string, string> = {
	name: 'Иван Иванов',
	position: 'Должность',
	email: 'demo@company.ru',
	phone: '+7 (999) 999-99-99',
	mobile: '+7 (999) 999-99-99',
	companyName: 'Компания',
	companyWebsite: 'https://example.com',
	companyLogoUrl: 'https://example.com/logo.png',
	blockTitle: 'Заголовок блока',
}

export function sampleValuesFor(fields: FieldSpec[]): Record<string, unknown> {
	const values: Record<string, unknown> = {}
	for (const field of fields) {
		values[field.key] = SAMPLES[field.key] ?? field.label
	}
	return values
}
