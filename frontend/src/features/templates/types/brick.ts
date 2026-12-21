// Типы каталога кирпичиков (backend: builder.BrickSpec/FieldSpec).
// Каталог приходит с бэка (GET /v1/bricks) и строит палитру и формы —
// фронтовых дублей определений кирпичиков больше нет.

export type BrickKind = 'row' | 'standalone_block'
export type BrickLevel = 'simple' | 'advanced'
export type ParamType = 'string' | 'int' | 'color' | 'field_ref' | 'items'
export type FieldType = 'string' | 'email' | 'phone' | 'url'

export interface ParamSpec {
	name: string
	label: string
	type: ParamType
	required?: boolean
	default?: unknown
	placeholder?: string
	help?: string
	allowFieldRef?: boolean
	itemFields?: ParamSpec[]
}

export interface BrickSpec {
	name: string
	title: string
	description: string
	category: string
	kind: BrickKind
	level: BrickLevel
	params: ParamSpec[]
}

export interface FieldSpec {
	key: string
	label: string
	group: string // employee | company | block | template
	type: FieldType
}

export interface BricksResponse {
	bricks: BrickSpec[]
	fields: FieldSpec[]
}
