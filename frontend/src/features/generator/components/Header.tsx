import { type ChangeEvent, type FC } from 'react'
import { Button, Paper, Stack, Typography } from '@mui/material'
import { UploadIcon } from 'lucide-mui'

import type { Template } from '@/features/templates/types/template'
import { useGetTemplatesQuery } from '@/features/templates/api/templateApiSlice'
import { TemplateSelect } from '@/features/templates/components/TemplateSelect'

type Props = {
	template?: Template
	onTemplateChange: (template: Template | undefined) => void
	onImport: (e: ChangeEvent<HTMLInputElement>) => void
	/** Идёт генерация/импорт — кнопка импорта недоступна. */
	busy?: boolean
}

export const Header: FC<Props> = ({ template, onTemplateChange, onImport, busy }) => {
	const { data: templates } = useGetTemplatesQuery({ activeOnly: true })

	return (
		<Paper variant='outlined' sx={{ p: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
			<Stack>
				{templates && template ? (
					<TemplateSelect options={templates.data || []} value={template} onChange={onTemplateChange} />
				) : null}

				<Typography variant='body2' sx={{ px: 1.5, color: '#6b7280', display: { xs: 'none', sm: 'block' } }}>
					{template?.description}
				</Typography>
			</Stack>

			<Stack direction={'row'} spacing={2} sx={{ height: 40 }}>
				<Stack>
					<Button
						variant='outlined'
						component='label'
						htmlFor='generator-csv-input'
						disabled={busy}
					>
						<UploadIcon sx={{ fontSize: 16, mr: 1 }} />
						Импорт CSV
					</Button>
					<input id='generator-csv-input' type='file' accept='.csv,text/csv' hidden onChange={onImport} />
				</Stack>
			</Stack>
		</Paper>
	)
}
