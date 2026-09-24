import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

import type { RootState } from '@/app/store'
import type { Block, StructureBlock } from './types/block'
import { blockRegistry } from './registry/blockRegistry'

type ConstructorState = {
	templateId: number | null
	name: string
	description: string
	blocks: Block[]
	selectedBlockId: string | null
	isDirty: boolean
}

const initialState: ConstructorState = {
	templateId: null,
	name: '',
	description: '',
	blocks: [],
	selectedBlockId: null,
	isDirty: false,
}

function uid(): string {
	return Math.random().toString(36).slice(2) + Date.now().toString(36)
}

// Блоки шаблона (структура бэкенда) -> блоки-пресеты редактора.
function toBlocks(structureBlocks: StructureBlock[]): Block[] {
	const result: Block[] = []
	for (const sb of structureBlocks) {
		const preset = blockRegistry[sb.type]
		if (!preset) continue
		result.push({
			id: sb.id ?? uid(),
			type: sb.type,
			variables: { ...preset.defaultVariables, ...(sb.variables ?? {}) },
		})
	}
	return result
}

const constructorSlice = createSlice({
	name: 'constructorBuilder',
	initialState,
	reducers: {
		setTemplate: (
			state,
			action: PayloadAction<{ id: number | null; name: string; description: string; blocks: unknown }>
		) => {
			const raw = action.payload.blocks as { blocks?: StructureBlock[] } | null | undefined
			const list = Array.isArray(raw?.blocks) ? (raw.blocks as StructureBlock[]) : []
			state.templateId = action.payload.id
			state.name = action.payload.name
			state.description = action.payload.description
			state.blocks = toBlocks(list)
			state.selectedBlockId = null
			state.isDirty = false
		},

		renameTemplate: (state, action: PayloadAction<string>) => {
			state.name = action.payload
			state.isDirty = true
		},
		setDescription: (state, action: PayloadAction<string>) => {
			state.description = action.payload
			state.isDirty = true
		},

		addBlock: (state, action: PayloadAction<string>) => {
			const def = blockRegistry[action.payload]
			if (!def) return
			state.blocks.push({
				id: uid(),
				type: def.type,
				variables: JSON.parse(JSON.stringify(def.defaultVariables)),
			})
			state.selectedBlockId = state.blocks[state.blocks.length - 1].id
			state.isDirty = true
		},
		removeBlock: (state, action: PayloadAction<string>) => {
			const idx = state.blocks.findIndex(b => b.id === action.payload)
			if (idx < 0) return
			state.blocks.splice(idx, 1)
			if (state.selectedBlockId === action.payload) state.selectedBlockId = null
			state.isDirty = true
		},
		moveBlock: (state, action: PayloadAction<{ id: string; direction: 'up' | 'down' }>) => {
			const { id, direction } = action.payload
			const idx = state.blocks.findIndex(b => b.id === id)
			if (idx < 0) return
			const target = direction === 'up' ? idx - 1 : idx + 1
			if (target < 0 || target >= state.blocks.length) return
			const [block] = state.blocks.splice(idx, 1)
			state.blocks.splice(target, 0, block)
			state.isDirty = true
		},
		selectBlock: (state, action: PayloadAction<string | null>) => {
			state.selectedBlockId = action.payload
		},
		updateBlockVariables: (state, action: PayloadAction<{ id: string; variables: Record<string, unknown> }>) => {
			const block = state.blocks.find(b => b.id === action.payload.id)
			if (block) {
				block.variables = action.payload.variables
				state.isDirty = true
			}
		},
		resetConstructor: () => initialState,
		markSaved: state => {
			state.isDirty = false
		},
	},
})

export const constructorPath = constructorSlice.name
export const constructorReducer = constructorSlice.reducer

export const getConstructorState = (state: RootState) => state[constructorPath]
export const getBlocks = (state: RootState) => state[constructorPath].blocks
export const getSelectedBlockId = (state: RootState) => state[constructorPath].selectedBlockId
export const getSelectedBlock = (state: RootState) =>
	state[constructorPath].blocks.find(b => b.id === state[constructorPath].selectedBlockId)

export const {
	setTemplate,
	renameTemplate,
	setDescription,
	addBlock,
	removeBlock,
	moveBlock,
	selectBlock,
	updateBlockVariables,
	resetConstructor,
	markSaved,
} = constructorSlice.actions