import { describe, expect, it } from 'vitest'

import type { FieldSpec } from '@/features/templates/types/brick'
import { applyDefaultValues, sampleValuesFor } from './blocks'

const field = (key: string, extra: Partial<FieldSpec> = {}): FieldSpec => ({
	key,
	label: key,
	group: 'company',
	type: 'string',
	...extra,
})

describe('sampleValuesFor', () => {
	it('prefers template default over sample', () => {
		const values = sampleValuesFor([
			field('companyName', { default: 'ООО «Силур»' }),
			field('companyWebsite'),
			field('name', { default: '   ' }),
		])

		expect(values.companyName).toBe('ООО «Силур»')
		expect(values.companyWebsite).toBe('https://www.sealur.ru')
		// Пустой (пробельный) дефолт не считается значением.
		expect(values.name).toBe('Иван Иванов')
	})
})

describe('applyDefaultValues', () => {
	it('overrides sample values with non-empty defaults only', () => {
		const values = { companyName: 'Образец', position: 'Должность' }

		const merged = applyDefaultValues(values, {
			companyName: 'ООО «Силур»',
			companyWebsite: 'https://sealur.ru',
			position: '  ',
			ext: null,
		})

		expect(merged).toEqual({
			companyName: 'ООО «Силур»',
			companyWebsite: 'https://sealur.ru',
			position: 'Должность',
		})
		// Исходная карта не мутируется.
		expect(values.companyName).toBe('Образец')
	})

	it('returns values unchanged without defaults', () => {
		const values = { name: 'Иван' }
		expect(applyDefaultValues(values)).toBe(values)
	})
})
