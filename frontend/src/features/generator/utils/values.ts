import type { FieldSpec } from '@/features/templates/types/brick'
import type { GridRow, GridValue } from '../types'

/**
 * Утилиты значений генератора.
 *
 * Форма строится только по полям, реально используемым в шаблоне
 * (GET /templates/:id/fields -> fields), поэтому все функции принимают
 * именно этот список полей шаблона, а не общий каталог доступных полей.
 */

/** Значение поля-целого (добавочный номер): строка/число → int, иначе null. */
export function parseIntValue(value: unknown): number | null {
	if (typeof value === 'number') return Number.isFinite(value) ? Math.trunc(value) : null
	if (typeof value === 'string') {
		const parsed = Number.parseInt(value.trim(), 10)
		return Number.isNaN(parsed) ? null : parsed
	}
	return null
}

/** Значение bool-поля: булево как есть, строки из CSV/дефолтов — по truthy-набору. */
export function parseBoolValue(value: unknown): boolean {
	if (typeof value === 'boolean') return value
	if (typeof value === 'number') return value !== 0
	if (typeof value === 'string') return ['true', '1', 'yes', 'y', 'да'].includes(value.trim().toLowerCase())
	return false
}

/** Тип ячейки грида по полю шаблона: ext — целое, bool-поля — переключатель, прочее — текст. */
export function fieldColumnKind(field: FieldSpec): 'bool' | 'int' | 'text' {
	if (field.type === 'bool') return 'bool'
	if (field.key === 'ext') return 'int'
	return 'text'
}

// Порядок колонок сотрудника в гриде: сначала то, что вводится руками,
// затем добавочный, мобильный и флаги мессенджеров. Ключи вне списка
// (пользовательские поля) сохраняют порядок шаблона после известных.
const EMPLOYEE_ORDER = ['name', 'position', 'local', 'ext', 'mobile', 'hasTelegram', 'hasWhatsApp']

// Группы полей: сотрудник → свои поля шаблона → компания в конце.
const GROUP_ORDER: Record<string, number> = { employee: 0, template: 1, company: 2 }

/**
 * Порядок колонок для таблицы данных: всё, что о компании, — в конце,
 * мобильный телефон — после добавочного и перед Telegram/WhatsApp.
 * Сортировка стабильная, поэтому незнакомые группы и поля не переставляются.
 */
export function sortFieldsForGrid(fields: FieldSpec[]): FieldSpec[] {
	const groupRank = (field: FieldSpec) => GROUP_ORDER[field.group] ?? GROUP_ORDER.template
	const employeeRank = (key: string) => {
		const index = EMPLOYEE_ORDER.indexOf(key)
		return index === -1 ? EMPLOYEE_ORDER.length : index
	}
	return [...fields].sort((a, b) => {
		const byGroup = groupRank(a) - groupRank(b)
		if (byGroup !== 0) return byGroup
		if (a.group === 'employee') return employeeRank(a.key) - employeeRank(b.key)
		return 0
	})
}

/** Поле заполняется автоматически, если у него есть непустое значение по умолчанию. */
export function isAutoFilled(field: FieldSpec): boolean {
	return (field.default ?? '').trim() !== ''
}

/** Начальные значения формы: дефолт поля из шаблона (или каталога), иначе пусто. */
export function initialValues(fields: FieldSpec[]): GridRow {
	const values: GridRow = {}
	for (const field of fields) {
		switch (fieldColumnKind(field)) {
			case 'bool':
				values[field.key] = parseBoolValue(field.default)
				break
			case 'int':
				values[field.key] = parseIntValue(field.default)
				break
			default:
				values[field.key] = field.default ?? ''
		}
	}
	return values
}

/**
 * Приводит строку неизвестного происхождения (черновик localStorage со
 * старыми строковыми значениями, CSV) к типам колонок грида по полям шаблона.
 */
export function normalizeRowValues(values: Record<string, unknown>, fields: FieldSpec[]): GridRow {
	const byKey = new Map(fields.map(field => [field.key, field]))
	const out: GridRow = {}
	for (const [key, value] of Object.entries(values)) {
		const field = byKey.get(key)
		const kind = field ? fieldColumnKind(field) : 'text'
		switch (kind) {
			case 'bool':
				out[key] = parseBoolValue(value)
				break
			case 'int':
				out[key] = parseIntValue(value)
				break
			default:
				out[key] = value == null ? '' : String(value)
		}
	}
	return out
}

/**
 * Значения строки к отправке: обрезка пробелов у текста, пустые ключи не
 * отправляем. Bool false не отправляем (отсутствие = false на рендере),
 * числа уходят как числа, null/undefined/пустые строки выпадают.
 */
export function cleanValues(values: Record<string, GridValue | undefined>): Record<string, unknown> {
	const out: Record<string, unknown> = {}
	for (const [key, value] of Object.entries(values)) {
		if (value === null || value === undefined) continue
		if (typeof value === 'boolean') {
			if (value) out[key] = true
		} else if (typeof value === 'number') {
			if (Number.isFinite(value)) out[key] = value
		} else {
			const trimmed = value.trim()
			if (trimmed !== '') out[key] = trimmed
		}
	}
	return out
}

/**
 * Человекочитаемое имя профиля данных из строки (как DisplayName на бэке):
 * первое непустое из name/fullName/email/local/companyName, иначе «Строка N».
 */
export function displayName(values: Record<string, unknown>, index: number): string {
	for (const key of ['name', 'fullName', 'email', 'local', 'companyName']) {
		const raw = values[key]
		const text = typeof raw === 'string' ? raw.trim() : raw == null ? '' : String(raw).trim()
		if (text !== '') return text
	}
	return `Строка ${index + 1}`
}

/** Есть ли в строке хоть одно непустое значение (пустые строки грида в генерацию не идут). */
export function hasValues(values: Record<string, unknown>): boolean {
	return Object.keys(values).length > 0
}

// Кандидаты в ключ файла в порядке приоритета (как deriveKey на бэке, плюс
// local — имейл карточки собирается сегментами {local}@{domain}, полного
// поля email может не быть вовсе).
const KEY_CANDIDATE_KEYS = ['email', 'local', 'name', 'fullName', 'companyName']

/**
 * Поле, из которого бэк выведет ключ файла при пачечной генерации/импорте
 * CSV: первое из полей шаблона в порядке KEY_CANDIDATE_KEYS, иначе первое
 * поле шаблона — чтобы deriveKey не споткнулся о пустые кандидаты.
 */
export function pickKeyField(fields: FieldSpec[]): string {
	for (const key of KEY_CANDIDATE_KEYS) {
		if (fields.some(field => field.key === key)) return key
	}
	return fields[0]?.key ?? ''
}
