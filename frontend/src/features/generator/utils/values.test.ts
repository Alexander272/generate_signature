import { describe, expect, it } from 'vitest'

import type { FieldSpec } from '@/features/templates/types/brick'
import {
	cleanValues,
	displayName,
	fieldColumnKind,
	hasValues,
	initialValues,
	isAutoFilled,
	normalizeRowValues,
	pickKeyField,
	sortFieldsForGrid,
} from './values'

const field = (key: string, extra: Partial<FieldSpec> = {}): FieldSpec => ({
	key,
	label: key,
	group: 'employee',
	type: 'string',
	...extra,
})

describe('initialValues', () => {
	it('prefills template defaults and leaves the rest empty', () => {
		expect(
			initialValues([
				field('name'),
				field('local'),
				field('companyName', { default: 'ООО «Силур»' }),
			]),
		).toEqual({ name: '', local: '', companyName: 'ООО «Силур»' })
	})
})

describe('typed columns (bool/int)', () => {
	it('initialValues converts bool default and ext to typed values', () => {
		expect(
			initialValues([
				field('hasTelegram', { type: 'bool' }),
				field('hasWhatsApp', { type: 'bool', default: 'true' }),
				field('ext', { type: 'phone', default: '111' }),
				field('name'),
			]),
		).toEqual({ hasTelegram: false, hasWhatsApp: true, ext: 111, name: '' })
	})

	it('cleanValues keeps true and numbers, drops false and null', () => {
		expect(
			cleanValues({ name: ' Иван ', hasTelegram: true, hasWhatsApp: false, ext: 42, mobile: null }),
		).toEqual({ name: 'Иван', hasTelegram: true, ext: 42 })
	})

	it('normalizeRowValues converts draft strings to column types', () => {
		const fields = [
			field('hasTelegram', { type: 'bool' }),
			field('hasWhatsApp', { type: 'bool' }),
			field('ext', { type: 'phone' }),
			field('name'),
		]
		expect(
			normalizeRowValues({ hasTelegram: 'true', hasWhatsApp: '0', ext: '111', name: 42 }, fields),
		).toEqual({ hasTelegram: true, hasWhatsApp: false, ext: 111, name: '42' })
	})

	it('fieldColumnKind maps bool type and ext key, phone mobile stays text', () => {
		expect(fieldColumnKind(field('hasTelegram', { type: 'bool' }))).toBe('bool')
		expect(fieldColumnKind(field('ext', { type: 'phone' }))).toBe('int')
		expect(fieldColumnKind(field('mobile', { type: 'phone' }))).toBe('text')
		expect(fieldColumnKind(field('name'))).toBe('text')
	})
})

describe('grid column order and auto-filled columns', () => {
	const fields = [
		field('companyName', { group: 'company', default: 'ООО «Силур»' }),
		field('hasWhatsApp', { type: 'bool' }),
		field('mobile', { type: 'phone' }),
		field('customNote', { group: 'template' }),
		field('ext', { type: 'phone' }),
		field('name'),
		field('hasTelegram', { type: 'bool' }),
		field('position'),
		field('companyWebsite', { group: 'company', default: 'https://sealur.ru' }),
	]

	it('puts company fields last, mobile between ext and messengers', () => {
		expect(sortFieldsForGrid(fields).map(f => f.key)).toEqual([
			'name',
			'position',
			'ext',
			'mobile',
			'hasTelegram',
			'hasWhatsApp',
			'customNote',
			'companyName',
			'companyWebsite',
		])
	})

	it('does not mutate the source list', () => {
		const source = [...fields]
		sortFieldsForGrid(source)
		expect(source.map(f => f.key)).toEqual(fields.map(f => f.key))
	})

	it('marks columns with a non-empty default as auto-filled', () => {
		expect(isAutoFilled(field('companyName', { default: 'ООО «Силур»' }))).toBe(true)
		expect(isAutoFilled(field('companyName', { default: '   ' }))).toBe(false)
		expect(isAutoFilled(field('name'))).toBe(false)
	})
})

describe('cleanValues', () => {
	it('trims and drops empty and null values', () => {
		expect(cleanValues({ name: '  Иван  ', local: '   ', ext: '', mobile: null })).toEqual({
			name: 'Иван',
		})
	})

	it('hasValues detects non-empty rows', () => {
		expect(hasValues(cleanValues({ name: 'Иван' }))).toBe(true)
		expect(hasValues(cleanValues({ name: '  ', local: null }))).toBe(false)
	})
})

describe('displayName', () => {
	it('prefers name, falls back through email/local, then row number', () => {
		expect(displayName({ name: 'Иван Петров', email: 'a@b.ru' }, 0)).toBe('Иван Петров')
		expect(displayName({ local: 'ivan.petrov' }, 0)).toBe('ivan.petrov')
		expect(displayName({ position: 'Инженер' }, 2)).toBe('Строка 3')
	})
})

describe('pickKeyField', () => {
	it('prefers email, then local (segmented card mail), then name', () => {
		expect(pickKeyField([field('name'), field('email')])).toBe('email')
		expect(pickKeyField([field('name'), field('local')])).toBe('local')
		expect(pickKeyField([field('position'), field('name')])).toBe('name')
	})

	it('falls back to first template field, empty list gives empty string', () => {
		expect(pickKeyField([field('position')])).toBe('position')
		expect(pickKeyField([])).toBe('')
	})
})
