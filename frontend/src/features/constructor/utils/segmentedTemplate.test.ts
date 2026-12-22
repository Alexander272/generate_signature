import { describe, expect, it } from 'vitest'

import { assembleTemplate, parseTemplate, parseTemplateValue, templateDefaults } from './segmentedTemplate'

describe('segmented template', () => {
	it('assembles email from local and editable domain segments', () => {
		const nodes = parseTemplate('{local}@{domain}')
		expect(assembleTemplate(nodes, { local: 'ivan', domain: 'sealur.ru' })).toBe('ivan@sealur.ru')
		expect(assembleTemplate(nodes, { local: 'ivan', domain: 'other.com' })).toBe('ivan@other.com')
		// Пустой обязательный сегмент — значение пустое целиком (строка скроется).
		expect(assembleTemplate(nodes, { local: '', domain: 'sealur.ru' })).toBe('')
		expect(assembleTemplate(nodes, { local: 'ivan', domain: '' })).toBe('')
	})

	it('parses assembled values back into segments', () => {
		const nodes = parseTemplate('{local}@{domain}')
		expect(parseTemplateValue(nodes, 'petr@manual.ru', { local: '', domain: 'sealur.ru' })).toEqual({
			local: 'petr',
			domain: 'manual.ru',
		})
	})

	it('omits optional group while its segment is empty (phone extension)', () => {
		const nodes = parseTemplate('{main}[ (доб. {ext})]')
		expect(assembleTemplate(nodes, { main: '+7 (342) 270-05-99', ext: '' })).toBe('+7 (342) 270-05-99')
		expect(assembleTemplate(nodes, { main: '+7 (342) 270-05-99', ext: '1234' })).toBe('+7 (342) 270-05-99 (доб. 1234)')
	})

	it('parses phone values with and without extension', () => {
		const nodes = parseTemplate('{main}[ (доб. {ext})]')
		const defaults = { main: '+7 (342) 270-05-99', ext: '' }
		expect(parseTemplateValue(nodes, '+7 (900) 111-22-33', defaults)).toEqual({
			main: '+7 (900) 111-22-33',
			ext: '',
		})
		expect(parseTemplateValue(nodes, '+7 (900) 111-22-33 (доб. 77)', defaults)).toEqual({
			main: '+7 (900) 111-22-33',
			ext: '77',
		})
	})

	it('templateDefaults assembles only when required segments are filled', () => {
		const phone = parseTemplate('{main}[ (доб. {ext})]')
		expect(templateDefaults(phone, { main: '+7 (342) 270-05-99', ext: '' })).toBe('+7 (342) 270-05-99')
		const email = parseTemplate('{local}@{domain}')
		expect(templateDefaults(email, { local: '', domain: 'sealur.ru' })).toBeUndefined()
		expect(templateDefaults(email, { local: 'a', domain: 'sealur.ru' })).toBe('a@sealur.ru')
	})

	it('falls back to segment defaults when value does not match the template', () => {
		const nodes = parseTemplate('{local}@{domain}')
		expect(parseTemplateValue(nodes, '{{email}}', { local: '', domain: 'sealur.ru' })).toEqual({
			local: '',
			domain: 'sealur.ru',
		})
		expect(parseTemplateValue(nodes, '', { local: '', domain: 'sealur.ru' })).toEqual({
			local: '',
			domain: 'sealur.ru',
		})
	})
})
