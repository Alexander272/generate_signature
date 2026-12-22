import type { ReactNode } from 'react'
import { BlocksIcon, FileSpreadsheetIcon, SignatureIcon } from 'lucide-mui'

interface Step {
	icon: ReactNode
	title: string
	text: string
}

export const steps: Step[] = [
	{
		icon: <BlocksIcon sx={{ fontSize: 28 }} />,
		title: '1. Соберите шаблон',
		text: 'Выберите готовый блок целиком или соберите подпись из кирпичиков в конструкторе. Поля для данных привязываются прямо к кирпичикам.',
	},
	{
		icon: <FileSpreadsheetIcon sx={{ fontSize: 28 }} />,
		title: '2. Заполните данные',
		text: 'Введите значения вручную в таблицу или загрузите CSV и сопоставьте колонки полям шаблона. Заполненные наборы сохраняются в базу.',
	},
	{
		icon: <SignatureIcon sx={{ fontSize: 28 }} />,
		title: '3. Сгенерируйте подписи',
		text: 'Посмотрите предпросмотр, подтвердите — и подписи лягут файлами на сервер. Их можно скачать по одной или пачкой в zip.',
	},
]
