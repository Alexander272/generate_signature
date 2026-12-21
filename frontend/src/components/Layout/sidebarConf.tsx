import type { ReactNode } from 'react'

import { AppRoutes } from '@/pages/router/routes'
import {
	BlocksIcon,
	FileSpreadsheetIcon,
	HomeIcon,
	LayoutTemplateIcon,
	SignatureIcon,
} from 'lucide-mui'

export interface SidebarItem {
	path: string
	label: string
	icon: ReactNode
	divider?: boolean
}

export interface SidebarConfig {
	items: SidebarItem[]
}

export const sidebarConfig: SidebarConfig = {
	items: [
		{ path: AppRoutes.Home, label: 'Главная', icon: <HomeIcon sx={{ fontSize: 20 }} /> },
		{ path: AppRoutes.Templates, label: 'Шаблоны', icon: <LayoutTemplateIcon sx={{ fontSize: 18 }} />, divider: true },
		{ path: AppRoutes.Constructor, label: 'Конструктор', icon: <BlocksIcon sx={{ fontSize: 18 }} /> },
		{ path: AppRoutes.Generator, label: 'Генератор', icon: <FileSpreadsheetIcon sx={{ fontSize: 18 }} /> },
		{ path: AppRoutes.Signatures, label: 'Подписи', icon: <SignatureIcon sx={{ fontSize: 18 }} /> },
	],
}
