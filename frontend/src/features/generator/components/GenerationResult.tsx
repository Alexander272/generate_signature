import type { FC } from 'react'
import { Chip, Paper, Stack, Typography } from '@mui/material'

import type { BatchResult } from '../types'

type Props = {
	result: BatchResult | null
}

/** Результат пачечной генерации/импорта: созданные ключи и ошибки по строкам. */
export const GenerationResult: FC<Props> = ({ result }) => {
	if (!result) return null

	return (
		<Paper variant='outlined' sx={{ p: 2 }}>
			<Stack spacing={1.5}>
				<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
					Результат: создано подписей — {result.generated.length}
				</Typography>
				{result.generated.length > 0 && (
					<Stack direction='row' spacing={1} sx={{ flexWrap: 'wrap' }}>
						{result.generated.map((key, i) => (
							<Chip key={`${key}-${i}`} label={key} size='small' variant='outlined' />
						))}
					</Stack>
				)}
				{result.failed.map((failure, i) => (
					<Typography key={i} variant='body2' color='error'>
						Строка {failure.index + 1}
						{failure.key ? ` (${failure.key})` : ''}: {failure.error}
					</Typography>
				))}
			</Stack>
		</Paper>
	)
}
