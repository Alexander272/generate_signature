import { describe, expect, it } from 'vitest'

import type { TemplateBlock } from '@/features/templates/types/template'
import {
	blockSummary,
	findBlock,
	findBlockPath,
	insertBlock,
	moveBlock,
	removeBlock,
	restoreBlock,
	updateBlock,
} from './blockTree'

const row = (instanceId: string, config: Record<string, unknown> = {}): TemplateBlock => ({
	instanceId,
	brick: 'textRow',
	enabled: true,
	config,
})

const fixture = (): TemplateBlock[] => [
	row('a', { text: 'Привет' }),
	{
		instanceId: 'cols',
		brick: 'twoColumns',
		enabled: true,
		config: {},
		columns: [
			[row('logo', { src: 'https://example.com/logo.png' })],
			[row('name', { text: '{{name}}' }), row('mail', { text: 'mail' })],
		],
	},
	row('b', { items: [{ text: 'x' }, { text: 'y' }] }),
]

describe('blockTree', () => {
	it('finds nested blocks and builds ancestor path', () => {
		const blocks = fixture()
		expect(findBlock(blocks, 'mail')?.instanceId).toBe('mail')
		expect(findBlockPath(blocks, 'mail').map(block => block.instanceId)).toEqual(['cols', 'mail'])
		expect(findBlockPath(blocks, 'missing')).toEqual([])
	})

	it('updates immutably', () => {
		const blocks = fixture()
		const next = updateBlock(blocks, 'name', block => ({ ...block, enabled: false }))
		expect(findBlock(next, 'name')?.enabled).toBe(false)
		expect(findBlock(blocks, 'name')?.enabled).toBe(true)
	})

	it('inserts into root and into a column', () => {
		const blocks = fixture()
		expect(insertBlock(blocks, row('c')).map(block => block.instanceId)).toEqual(['a', 'cols', 'b', 'c'])
		const withColumnChild = insertBlock(blocks, row('phone'), { parentInstanceId: 'cols', columnIndex: 1 })
		expect(findBlock(withColumnChild, 'cols')?.columns?.[1].map(block => block.instanceId)).toEqual([
			'name',
			'mail',
			'phone',
		])
	})

	it('removes nested blocks and restores them to the same place', () => {
		const blocks = fixture()
		const { blocks: next, removed } = removeBlock(blocks, 'name')
		expect(removed).toMatchObject({ target: { parentInstanceId: 'cols', columnIndex: 1 }, index: 0 })
		expect(findBlock(next, 'name')).toBeUndefined()
		if (!removed) throw new Error('removed snapshot expected')
		expect(restoreBlock(next, removed)).toEqual(blocks)
	})

	it('removes root blocks with their location', () => {
		const blocks = fixture()
		const { blocks: next, removed } = removeBlock(blocks, 'a')
		expect(removed?.target).toEqual({})
		expect(next.map(block => block.instanceId)).toEqual(['cols', 'b'])
	})

	it('moves within root list and within a column, respecting bounds', () => {
		const blocks = fixture()
		expect(moveBlock(blocks, 'b', -1).map(block => block.instanceId)).toEqual(['a', 'b', 'cols'])
		const moved = moveBlock(blocks, 'mail', -1)
		expect(findBlock(moved, 'cols')?.columns?.[1].map(block => block.instanceId)).toEqual(['mail', 'name'])
		// Граница списка — no-op по содержанию.
		expect(moveBlock(blocks, 'a', -1)).toEqual(blocks)
	})

	it('summarizes blocks for the tree', () => {
		const blocks = fixture()
		expect(blockSummary(blocks[0])).toBe('Привет')
		expect(blockSummary(blocks[1])).toBe('частей: 3')
		expect(blockSummary(blocks[2])).toBe('элементов: 2')
	})
})
