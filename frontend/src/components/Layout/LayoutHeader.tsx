import { AppBar, Box, Button, Stack, Toolbar } from '@mui/material'
import { NavLink } from 'react-router'

import logo from '@/assets/logo.webp'
import { AppRoutes } from '@/pages/router/routes'

const nav = [
	{ to: AppRoutes.Dashboard, label: 'Дашборд' },
	{ to: AppRoutes.Constructor, label: 'Редактор' },
	{ to: AppRoutes.Generator, label: 'Генератор' },
	{ to: AppRoutes.Automations, label: 'Автоматизации' },
]

const NavSection = () => (
	<Stack direction={'row'} spacing={1} alignItems={'center'} height={'100%'}>
		{nav.map(item => (
			<Button
				key={item.to}
				component={NavLink}
				to={item.to}
				sx={{
					color: 'inherit',
					textTransform: 'none',
					borderRadius: 2,
					'&.active': { bgcolor: 'rgba(255,255,255,0.15)' },
				}}
			>
				{item.label}
			</Button>
		))}
	</Stack>
)

export const LayoutHeader = () => {
	return (
		<AppBar position='static' sx={{ borderRadius: 0, bgcolor: '#4F46E5' }}>
			<Toolbar sx={{ justifyContent: 'space-between', alignItems: 'inherit' }}>
				<Box alignSelf={'center'} display={'flex'} alignItems={'center'}>
					<img height={46} width={157} src={logo} alt='logo' />
				</Box>

				<NavSection />
			</Toolbar>
		</AppBar>
	)
}