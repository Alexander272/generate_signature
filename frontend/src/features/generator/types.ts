import type { FieldSpec } from '@/features/templates/types/brick'

// Значение ячейки грида: текст, число (int-колонка добавочного номера),
// булево (switch-колонка мессенджеров); null — очищено правкой в гриде.
export type GridValue = string | number | boolean | null

// Строка грида генератора: значение ячейки по ключу поля шаблона.
export type GridRow = Record<string, GridValue>

// Ответ GET /v1/templates/:id/fields: fields — только поля, реально
// привязанные в шаблоне (форма генератора строится по ним), availableFields —
// все поля пикера редактора (генератору не нужны).
export interface TemplateFieldsResponse {
	fields: FieldSpec[]
	availableFields: FieldSpec[]
}

export interface BatchFailure {
	index: number
	key?: string
	signatureDataId?: string
	error: string
}

// Результат пачечной генерации (generation.BatchResult на бэке).
export interface BatchResult {
	templateId: string
	generated: string[]
	failed: BatchFailure[]
}

export interface ImportedSignatureData {
	id: string
	templateId?: string
	name: string
	values: Record<string, unknown>
}

// Сохранённый набор значений (signature-data на бэке): строка грида после
// генерации остаётся в БД как профиль, по нему можно перегенерировать.
export interface SignatureData {
	id: string
	templateId?: string
	name: string
	values: Record<string, unknown>
	createdAt?: string
	updatedAt?: string
}

// Ответ POST /v1/templates/:id/import-csv.
export interface CsvImportResponse {
	created: ImportedSignatureData[]
	count: number
	failed: Array<{ index: number; error: string }>
	generation?: BatchResult
}
