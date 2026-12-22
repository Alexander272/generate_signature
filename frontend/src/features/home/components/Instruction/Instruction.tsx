import type { FC } from 'react'
import { Card, CardContent, Stack, Typography, Box } from '@mui/material'

import { steps } from './steps'

export const Instruction: FC = () => {
	return (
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
						<Stack spacing={1.5} direction={'row'} sx={{ mb: 2, alignItems: 'flex-end' }}>
							<Box sx={{ color: 'primary.main', display: 'flex' }}>{step.icon}</Box>
							<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
								{step.title}
							</Typography>
						</Stack>

						<Typography variant='body2' color='text.secondary'>
							{step.text}
						</Typography>
					</CardContent>
				</Card>
			))}
		</Box>
	)
}
