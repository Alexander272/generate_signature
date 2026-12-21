import { Paper, Stack, Typography } from '@mui/material'

import { PageBox } from '@/components/PageBox/PageBox'

interface Props {
	title: string
	description: string
}

// Временная заглушка раздела: заменяется настоящей страницей следующим шагом.
export const PlaceholderPage = ({ title, description }: Props) => (
	<PageBox>
		<Stack spacing={2} sx={{ pb: 3 }}>
			<Typography variant='h5' sx={{ fontWeight: 600 }}>
				{title}
			</Typography>
			<Paper variant='outlined' sx={{ p: 3, maxWidth: 640 }}>
				<Stack spacing={1}>
					<Typography color='text.secondary'>{description}</Typography>
					<Typography variant='body2' color='text.secondary'>
						Страница в разработке — её соберём следующим шагом.
					</Typography>
				</Stack>
			</Paper>
		</Stack>
	</PageBox>
)
