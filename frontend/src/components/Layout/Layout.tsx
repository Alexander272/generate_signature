import { useState, Suspense } from 'react'
import { Outlet } from 'react-router'
import { Box, Stack } from '@mui/material'

import { Fallback } from '@/components/Fallback/Fallback'
import { MobileHeader } from './MobileHeader'
import { Sidebar } from './Sidebar'
import { sidebarConfig } from './sidebarConf'

export const Layout = () => {
	const [mobileOpen, setMobileOpen] = useState(false)

	return (
		<Box sx={{ minHeight: '100vh', height: '100vh', display: 'flex', flexDirection: 'column', pb: 2 }}>
			<MobileHeader onMenuClick={() => setMobileOpen(v => !v)} />

			<Stack direction='row' sx={{ flexGrow: 1, overflow: 'hidden' }}>
				<Sidebar
					config={sidebarConfig}
					mobileOpen={mobileOpen}
					onMobileClose={() => setMobileOpen(false)}
				/>

				<Suspense fallback={<Fallback />}>
					<Outlet />
				</Suspense>
			</Stack>
		</Box>
	)
}

export default Layout
