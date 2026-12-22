import type { FC } from 'react'
import { Stack, Typography } from '@mui/material'

import { Instruction } from '../components/Instruction/Instruction'
import { Sections } from '../components/Sections/Sections'

export const Home: FC = () => {
	return (
		<Stack spacing={3} sx={{ pb: 3 }}>
			<Stack>
				<Typography variant='h5' sx={{ fontWeight: 700, color: '#1f2937' }}>
					Генератор подписей
				</Typography>
				<Typography variant='body2' sx={{ color: '#6b7280', display: { xs: 'none', sm: 'block' } }}>
					Шаблоны для почтовых подписей из кирпичиков: собирайте дизайн один раз, а данные подставляйте для
					каждого сотрудника — вручную или из CSV.
				</Typography>
			</Stack>

			<Instruction />
			<Sections />
		</Stack>
	)
}
