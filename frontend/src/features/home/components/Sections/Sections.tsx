import { Card, CardActionArea, CardContent, Stack, Typography, Box } from '@mui/material'
import { Link } from 'react-router'

import { sections } from './parts'

export const Sections = () => {
	return (
		<Stack spacing={1}>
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
								<Stack spacing={1.5} direction={'row'} sx={{ mb: 2, alignItems: 'flex-end' }}>
									<Box sx={{ color: 'primary.main', display: 'flex' }}>{section.icon}</Box>
									<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
										{section.title}
									</Typography>
								</Stack>

								<Typography variant='body2' color='text.secondary'>
									{section.text}
								</Typography>
							</CardContent>
						</CardActionArea>
					</Card>
				))}
			</Box>
		</Stack>
	)
}
