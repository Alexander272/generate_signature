import type { BlockCell, BlockType } from '../types/block'

// Пресеты блоков. Каждый пресет раскрывается в «сырую» структуру атомов,
// которую понимает бэкенд (blocks -> cells -> atoms со ссылками {{var}}).
// Значения переменных хранятся в Block.variables и подставляются на бэкенде.

const notEmpty = (v: string) => ({ var: v, op: 'not_empty' as const })

export const blockRegistry: Record<string, BlockType> = {
	header: {
		type: 'header',
		label: 'Баннер',
		icon: '🖼️',
		description: 'Верхний баннер подписи (картинка)',
		layout: { type: 'vertical', gap: 0 },
		conditions: [notEmpty('bannerSrc')],
		defaultVariables: { bannerSrc: '', bannerAlt: 'Силур' },
		editorFields: [
			{ key: 'bannerSrc', label: 'Баннер (изображение)', type: 'image' },
			{ key: 'bannerAlt', label: 'Альт баннера', type: 'text' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [{ type: 'banner', value: '{{bannerSrc}}', config: { width: 'full', alt: '{{bannerAlt}}' } }],
			},
		],
	},

	contacts: {
		type: 'contacts',
		label: 'Контакты',
		icon: '🧑‍💼',
		description: 'Логотип + ФИО, должность, e-mail, телефоны, сайт',
		layout: { type: 'columns', columns: 2, gap: 0 },
		defaultVariables: {
			name: '',
			position: '',
			email: '',
			workPhone: '',
			mobile: '',
			greeting: 'С уважением,',
			website: 'https://sealur.ru/',
			logo: '',
			alt: 'sealur.ru',
			accentColor: '#042e60',
		},
		editorFields: [
			{ key: 'greeting', label: 'Приветствие', type: 'text' },
			{ key: 'name', label: 'ФИО', type: 'text' },
			{ key: 'position', label: 'Должность', type: 'text' },
			{ key: 'email', label: 'E-Mail', type: 'text' },
			{ key: 'workPhone', label: 'Рабочий телефон', type: 'text' },
			{ key: 'mobile', label: 'Мобильный телефон', type: 'text' },
			{ key: 'website', label: 'Сайт', type: 'text' },
			{ key: 'logo', label: 'Логотип', type: 'image' },
			{ key: 'alt', label: 'Alt логотипа', type: 'text' },
			{ key: 'accentColor', label: 'Акцентный цвет', type: 'color' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{
						type: 'logo',
						value: '{{logo}}',
						config: { width: 150, alt: '{{alt}}', align: 'center', href: 'https://sealur.ru/' },
					},
				],
				borders: [{ side: 'right', color: '#2f5581', width: 3 }],
				padding: { top: 0, right: 20, bottom: 0, left: 0 },
				width: 180,
			},
			{
				atoms: [
					{ type: 'text', value: '{{greeting}}' },
					{
						type: 'name',
						value: '{{name}}',
						config: { color: '{{accentColor}}', weight: 'bold' },
						conditions: [notEmpty('name')],
					},
					{ type: 'text', value: '{{position}}', conditions: [notEmpty('position')] },
					{
						type: 'email',
						value: '{{email}}',
						label: { text: 'E-Mail:', bold: true, color: '{{accentColor}}' },
						conditions: [notEmpty('email')],
					},
					{
						type: 'phone',
						value: '{{workPhone}}',
						label: { text: 'Тел.:', bold: true, color: '{{accentColor}}' },
						conditions: [notEmpty('workPhone')],
					},
					{
						type: 'mobile',
						value: '{{mobile}}',
						label: { text: 'Моб.тел.:', bold: true, color: '{{accentColor}}' },
						conditions: [notEmpty('mobile')],
					},
					{
						type: 'website',
						value: '{{website}}',
						conditions: [notEmpty('website')],
					},
				],
				padding: { top: 0, right: 0, bottom: 0, left: 30 },
			},
		],
	},

	links: {
		type: 'links',
		label: 'Ссылки',
		icon: '🔗',
		description: 'Сетка ссылок с заголовком (массив {{links}})',
		layout: { type: 'vertical', gap: 4 },
		defaultVariables: {
			linksTitle: 'Наши ресурсы',
			links: [
				{ label: 'www.sealur.ru', link: 'https://sealur.ru/' },
				{ label: 'Портал', link: 'https://portal.sealur.ru' },
			],
			linksColumns: 2,
			accentColor: '#042e60',
			linksBg: '#f2f6ff',
		},
		editorFields: [
			{ key: 'linksTitle', label: 'Заголовок ссылок', type: 'text' },
			{ key: 'links', label: 'Ссылки', type: 'links' },
			{ key: 'linksColumns', label: 'Колонок', type: 'number' },
			{ key: 'accentColor', label: 'Цвет ссылок', type: 'color' },
			{ key: 'linksBg', label: 'Цвет фона', type: 'color' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{
						type: 'text',
						value: '{{linksTitle}}',
						config: { weight: 'bold', color: '{{accentColor}}' },
						conditions: [notEmpty('links')],
					},
					{
						type: 'links',
						value: 'links',
						config: { columns: '{{linksColumns}}', color: '{{accentColor}}', bgColor: '{{linksBg}}' },
						conditions: [notEmpty('links')],
					},
				],
			},
		],
	},

	disclaimer: {
		type: 'disclaimer',
		label: 'Дисклеймер',
		icon: '📋',
		description: 'Уведомление об использовании ЭДО',
		layout: { type: 'vertical', gap: 0 },
		defaultVariables: {
			text1: 'В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»).',
			text2: 'Если вы пользуетесь ЭДО, вы можете выслать нам приглашение.',
		},
		editorFields: [
			{ key: 'text1', label: 'Текст 1', type: 'textarea' },
			{ key: 'text2', label: 'Текст 2', type: 'textarea' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{ type: 'disclaimer', value: '{{text1}}', conditions: [notEmpty('text1')] },
					{ type: 'disclaimer', value: '{{text2}}', conditions: [notEmpty('text2')] },
				],
			},
		],
	},

	logo: {
		type: 'logo',
		label: 'Логотип',
		icon: '🏢',
		description: 'Отдельное изображение-логотип',
		layout: { type: 'vertical', gap: 0 },
		defaultVariables: { logo: '', alt: 'sealur.ru' },
		editorFields: [
			{ key: 'logo', label: 'Логотип', type: 'image' },
			{ key: 'alt', label: 'Alt текст', type: 'text' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{ type: 'logo', value: '{{logo}}', config: { width: 150, alt: '{{alt}}', align: 'center' } },
				],
			},
		],
	},

	phone: {
		type: 'phone',
		label: 'Телефоны',
		icon: '📞',
		description: 'Рабочий и мобильный телефон',
		layout: { type: 'vertical', gap: 0 },
		defaultVariables: { workPhone: '', mobile: '', accentColor: '#042e60' },
		editorFields: [
			{ key: 'workPhone', label: 'Рабочий телефон', type: 'text' },
			{ key: 'mobile', label: 'Мобильный телефон', type: 'text' },
			{ key: 'accentColor', label: 'Акцентный цвет', type: 'color' },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{
						type: 'phone',
						value: '{{workPhone}}',
						label: { text: 'Тел.:', bold: true, color: '{{accentColor}}' },
						conditions: [notEmpty('workPhone')],
					},
					{
						type: 'mobile',
						value: '{{mobile}}',
						label: { text: 'Моб.тел.:', bold: true, color: '{{accentColor}}' },
						conditions: [notEmpty('mobile')],
					},
				],
			},
		],
	},

	custom: {
		type: 'custom',
		label: 'Свой блок',
		icon: '✏️',
		description: 'Произвольный текст и/или изображение',
		layout: { type: 'vertical', gap: 4 },
		defaultVariables: { text: '', image: '', alt: '', align: 'left', color: '#000000' },
		editorFields: [
			{ key: 'text', label: 'Текст', type: 'textarea' },
			{ key: 'image', label: 'Изображение', type: 'image' },
			{ key: 'alt', label: 'Alt изображения', type: 'text' },
			{ key: 'color', label: 'Цвет текста', type: 'color' },
			{ key: 'align', label: 'Выравнивание', type: 'select', options: ['left', 'center', 'right'] },
		],
		buildCells: (): BlockCell[] => [
			{
				atoms: [
					{
						type: 'text',
						value: '{{text}}',
						config: { align: '{{align}}', color: '{{color}}' },
						conditions: [notEmpty('text')],
					},
					{
						type: 'image',
						value: '{{image}}',
						config: { alt: '{{alt}}', align: '{{align}}' },
						conditions: [notEmpty('image')],
					},
				],
			},
		],
	},
}

export const blockList = Object.values(blockRegistry)

// Все ключи-переменные, известные пресетам (для схемы переменных шаблона).
export function templateVariablesFromBlocks(types: string[]): Array<{ key: string; label: string; type: string; default: unknown }> {
	const map = new Map<string, { key: string; label: string; type: string; default: unknown }>()
	for (const type of types) {
		const def = blockRegistry[type]
		if (!def) continue
		for (const field of def.editorFields) {
			if (!map.has(field.key)) {
				map.set(field.key, { key: field.key, label: field.label, type: field.type, default: def.defaultVariables[field.key] })
			}
		}
	}
	return Array.from(map.values())
}