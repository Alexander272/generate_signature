import { Stack, TextField, Typography } from '@mui/material'

import { UploadImage } from '@/components/UploadImage/UploadImage'
import { fileToBase64 } from '@/utils/file'

type Props = {
	label: string
	value: unknown
	onChange: (value: string) => void
}

export const ImageField = ({ label, value, onChange }: Props) => {
	const current = (value as string) || ''

	return (
		<Stack spacing={1}>
			<Typography variant='subtitle2' color='text.secondary'>
				{label}
			</Typography>
			{current && <TextField size='small' value={current.startsWith('data:') ? '(файл)' : current} disabled label='Ссылка или файл' />}
			<UploadImage
				value={current}
				onChange={async file => {
					if (file) {
						onChange((await fileToBase64(file)) as string)
					} else {
						onChange('')
					}
				}}
			/>
		</Stack>
	)
}