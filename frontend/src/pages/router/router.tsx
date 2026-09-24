import { createBrowserRouter, type RouteObject } from 'react-router'

import { Layout } from '@/components/Layout/Layout'
import { NotFound } from '@/pages/notFound/NotFoundLazy'
import { Constructor } from '@/pages/constructor/ConstructorLazy'
import { Generator } from '@/pages/generator/GeneratorLazy'
import { Dashboard } from '@/pages/dashboard/DashboardLazy'
import { Automations } from '@/pages/automations/AutomationsLazy'
import { AppRoutes } from './routes'

const config: RouteObject[] = [
	{
		element: <Layout />,
		errorElement: <NotFound />,
		children: [
			{
				path: AppRoutes.Dashboard,
				element: <Dashboard />,
			},
			{
				path: AppRoutes.Constructor,
				element: <Constructor />,
			},
			{
				path: AppRoutes.Generator,
				element: <Generator />,
			},
			{
				path: AppRoutes.Automations,
				element: <Automations />,
			},
		],
	},
]

export const router = createBrowserRouter(config)