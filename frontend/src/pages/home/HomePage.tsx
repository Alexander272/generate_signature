import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Box, Card, CardActionArea, CardContent, Stack, Typography } from '@mui/material'
import {
	BlocksIcon,
	FileSpreadsheetIcon,
	LayoutTemplateIcon,
	MailPlusIcon,
	SignatureIcon,
} from 'lucide-mui'

import { PageBox } from '@/components/PageBox/PageBox'
import { AppRoutes } from '@/pages/router/routes'

interface Step {
	icon: ReactNode
	title: string
	text: string
}

const steps: Step[] = [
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

interface Section {
	path: string
	icon: ReactNode
	title: string
	text: string
}

const sections: Section[] = [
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

export default function HomePage() {
	return (
		<PageBox>
			<Stack spacing={3} sx={{ pb: 3 }}>
				<Stack spacing={1}>
					<Typography variant='h4' sx={{ fontWeight: 600 }}>
						Генератор подписей
					</Typography>
					<Typography color='text.secondary' sx={{ maxWidth: 720 }}>
						Шаблоны для почтовых подписей из кирпичиков: собирайте дизайн один раз, а данные
						подставляйте для каждого сотрудника — вручную или из CSV.
					</Typography>
				</Stack>

				<Box
					sx={{
						display: 'grid',
						gridTemplateColumns: { xs: '1fr', md: 'repeat(3, 1fr)' },
						gap: 2,
					}}
				>
					{steps.map(step => (
						<Card key={step.title} variant='outlined' sx={{ height: '100%' }}>
							<CardContent>
								<Stack spacing={1.5}>
									<Box sx={{ color: 'primary.main', display: 'flex' }}>{step.icon}</Box>
									<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
										{step.title}
									</Typography>
									<Typography variant='body2' color='text.secondary'>
										{step.text}
									</Typography>
								</Stack>
							</CardContent>
						</Card>
					))}
				</Box>

				<Typography variant='h6' sx={{ fontWeight: 600 }}>
					Разделы
				</Typography>

				<Box
					sx={{
						display: 'grid',
						gridTemplateColumns: { xs: '1fr', sm: 'repeat(2, 1fr)', lg: 'repeat(4, 1fr)' },
						gap: 2,
					}}
				>
					{sections.map(section => (
						<Card key={section.path} variant='outlined' sx={{ height: '100%' }}>
							<CardActionArea component={Link} to={section.path} sx={{ height: '100%' }}>
								<CardContent>
									<Stack spacing={1.5} sx={{ height: '100%' }}>
										<Box sx={{ color: 'primary.main', display: 'flex' }}>{section.icon}</Box>
										<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
											{section.title}
										</Typography>
										<Typography variant='body2' color='text.secondary'>
											{section.text}
										</Typography>
									</Stack>
								</CardContent>
							</CardActionArea>
						</Card>
					))}
				</Box>
			</Stack>
		</PageBox>
	)
}
