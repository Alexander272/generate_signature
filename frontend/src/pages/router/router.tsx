import { createBrowserRouter, type RouteObject } from 'react-router'

import { Layout } from '@/components/Layout/Layout'
import { Home } from '@/pages/home/HomeLazy'
import { NotFound } from '@/pages/notFound/NotFoundLazy'
import { PlaceholderPage } from '@/pages/placeholder/PlaceholderPage'
import { AppRoutes } from './routes'

const config: RouteObject[] = [
	{
		element: <Layout />,
		errorElement: <NotFound />,
		children: [
			{ index: true, element: <Home /> },
			{
				path: AppRoutes.Templates.slice(1),
				element: (
					<PlaceholderPage
						title='Шаблоны'
						description='Сохранённые шаблоны подписей: список, создание, редактирование и активация.'
					/>
				),
			},
			{
				path: AppRoutes.Constructor.slice(1),
				element: (
					<PlaceholderPage
						title='Конструктор'
						description='Сборка шаблонов из готовых блоков и кирпичиков с предпросмотром.'
					/>
				),
			},
			{
				path: AppRoutes.Generator.slice(1),
				element: (
					<PlaceholderPage
						title='Генератор'
						description='Заполнение данных вручную или из CSV, предпросмотр и генерация подписей пачкой.'
					/>
				),
			},
			{
				path: AppRoutes.Signatures.slice(1),
				element: (
					<PlaceholderPage
						title='Сгенерированные подписи'
						description='Файлы подписей на сервере: реестр, скачивание по одной или zip-архивом, перегенерация после правок шаблона.'
					/>
				),
			},
		],
	},
]

export const router = createBrowserRouter(config)
