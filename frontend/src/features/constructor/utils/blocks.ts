import type { BrickSpec, FieldSpec, ParamSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { parseTemplate, templateDefaults } from './segmentedTemplate'

export const uid = (): string =>
	typeof crypto !== 'undefined' && 'randomUUID' in crypto
		? crypto.randomUUID()
		: `b-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`

function defaultItem(spec: ParamSpec): Record<string, unknown> {
	const item: Record<string, unknown> = {}
	for (const field of spec.itemFields ?? []) {
		item[field.name] = defaultValue(field) ?? ''
	}
	return item
}

// Дефолт параметра по спецификации, рекурсивно: группа — вложенный объект
// из дефолтов своих полей, items — список из одного элемента. Поля без
// default в группу не попадают (undefined), чтобы не писать '' в int и т.п.
function defaultValue(spec: ParamSpec): unknown {
	// Сегментный параметр: дефолт собирается из дефолтов сегментов, если
	// обязательные сегменты заполнены (см. templateDefaults).
	if (spec.template && spec.segments?.length) {
		const defaults = Object.fromEntries(spec.segments.map(segment => [segment.name, segment.default ?? '']))
		return templateDefaults(parseTemplate(spec.template), defaults)
	}
	if (spec.type === 'group') {
		const value: Record<string, unknown> = {}
		for (const field of spec.fields ?? []) {
			const fieldDefault = defaultValue(field)
			if (fieldDefault !== undefined) value[field.name] = fieldDefault
		}
		return value
	}
	if (spec.type === 'items') return [defaultItem(spec)]
	return spec.default
}

/** Блок с дефолтным конфигом из спецификации кирпичика. */
export function createBlock(spec: BrickSpec): TemplateBlock {
	const config: Record<string, unknown> = {}
	for (const param of spec.params) {
		const value = defaultValue(param)
		if (value !== undefined) config[param.name] = value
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
	position: 'Ваша должность',
	local: 'test',
	ext: '111',
	phone: '+7 (342) 270-05-99 (Доб. 111)',
	mobile: '+7 (999) 999-99-99',
	companyName: '«Силур»',
	companyWebsite: 'https://www.sealur.ru',
	companyLogoUrl: 'https://cloud.sealur.ru/index.php/s/jGrNdH68tcQqdHW/download',
}

export function sampleValuesFor(fields: FieldSpec[]): Record<string, unknown> {
	const values: Record<string, unknown> = {}
	for (const field of fields) {
		// Общее значение шаблона (FieldSpec.default) честнее демо-образца:
		// превью должно показывать то, что реально уйдёт в подпись.
		values[field.key] = field.default?.trim() ? field.default : (SAMPLES[field.key] ?? field.label)
	}
	return values
}

/**
 * Накладывает общие значения шаблона поверх демо-значений превью:
 * непустое общее значение побеждает образец (превью в конструкторе
 * показывает реальные company-данные шаблона, а не заглушку).
 */
export function applyDefaultValues(
	values: Record<string, unknown>,
	defaults?: Record<string, unknown>,
): Record<string, unknown> {
	if (!defaults) return values
	const out = { ...values }
	for (const [key, value] of Object.entries(defaults)) {
		if (value != null && String(value).trim() !== '') out[key] = value
	}
	return out
}
