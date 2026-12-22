import type { ReactNode } from 'react'
import { BlocksIcon, FileSpreadsheetIcon, LayoutTemplateIcon, MailPlusIcon } from 'lucide-mui'

import { AppRoutes } from '@/pages/router/routes'

interface Section {
	path: string
	icon: ReactNode
	title: string
	text: string
}

export const sections: Section[] = [
	{
		path: AppRoutes.Templates,
		icon: <LayoutTemplateIcon sx={{ fontSize: 22 }} />,
		title: 'Шаблоны',
		text: 'Список сохранённых шаблонов подписей: просмотр, редактирование, активация.',
	},
	{
		path: AppRoutes.Constructor,
		icon: <BlocksIcon sx={{ fontSize: 22 }} />,
		title: 'Конструктор',
		text: 'Простой режим из готовых блоков и расширенный — из кирпичиков, с живым предпросмотром.',
	},
	{
		path: AppRoutes.Generator,
		icon: <FileSpreadsheetIcon sx={{ fontSize: 22 }} />,
		title: 'Генератор',
		text: 'Данные вручную или из CSV, предпросмотр и генерация подписей пачкой.',
	},
	{
		path: AppRoutes.Signatures,
		icon: <MailPlusIcon sx={{ fontSize: 22 }} />,
		title: 'Сгенерированные подписи',
		text: 'Реестр файлов на сервере: кому какая подпись выдана и когда её можно перегенерировать.',
	},
]
