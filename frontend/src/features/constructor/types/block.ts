export interface EditorField {
	key: string
	label: string
	type: 'text' | 'number' | 'color' | 'checkbox' | 'textarea' | 'select' | 'links' | 'image'
	options?: string[]
}

export type AtomConditionOp = 'empty' | 'not_empty' | 'bool_true' | 'bool_false'

export interface AtomCondition {
	var: string
	op: AtomConditionOp
}

export interface AtomLabel {
	text: string
	bold?: boolean
	color?: string
}

export interface Atom {
	type: string
	value: string
	config?: Record<string, unknown>
	label?: AtomLabel
	conditions?: AtomCondition[]
}

export interface BlockCell {
	atoms: Atom[]
	width?: number
	padding?: { top: number; right: number; bottom: number; left: number }
	borders?: Array<{ side: string; color: string; width: number }>
}

export interface BlockType {
	type: string
	label: string
	icon: string
	description: string
	layout: { type: 'vertical' | 'columns'; columns?: number; gap?: number }
	conditions?: AtomCondition[]
	defaultVariables: Record<string, unknown>
	editorFields: EditorField[]
	buildCells: () => BlockCell[]
}

export interface Block {
	id: string
	type: string
	variables: Record<string, unknown>
}

export interface StructureBlock {
	id?: string
	type: string
	layout?: unknown
	config?: Record<string, unknown>
	variables: Record<string, unknown>
	cells: BlockCell[]
	conditions?: AtomCondition[]
}

export interface TemplateVariable {
	key: string
	label: string
	type: string
	default?: unknown
}

export interface TemplateListItem {
	id: number
	name: string
	description: string
	updatedAt: string
}

export interface Template {
	id: number
	name: string
	description: string
	blocks: { blocks?: StructureBlock[] } | unknown
	variables?: TemplateVariable[]
	createdAt: string
	updatedAt: string
}

export interface GenerationListItem {
	id: number
	templateId: number
	templateName: string
	name: string
	rowsCount: number
	createdAt: string
	updatedAt: string
}

export interface GenerationDetail {
	id: number
	templateId: number
	templateName: string
	name: string
	headers: string[]
	createdAt: string
	updatedAt: string
	data?: unknown
}