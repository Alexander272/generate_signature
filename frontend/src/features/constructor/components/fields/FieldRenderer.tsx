import { Checkbox as MuiCheckbox, FormControlLabel, MenuItem, TextField } from '@mui/material'

import type { EditorField } from '../../types/block'
import { ImageField } from './ImageField'
import { LinksField } from './LinksField'

type Props = {
	field: EditorField
	value: unknown
	onChange: (value: unknown) => void
}

export const FieldRenderer = ({ field, value, onChange }: Props) => {
	switch (field.type) {
		case 'image':
			return <ImageField label={field.label} value={value} onChange={v => onChange(v)} />
		case 'checkbox':
			return (
				<FormControlLabel
					control={<MuiCheckbox checked={Boolean(value)} onChange={(_, c) => onChange(c)} />}
					label={field.label}
				/>
			)
		case 'number':
			return (
				<TextField
					fullWidth
					size='small'
					label={field.label}
					type='number'
					value={(value as number) ?? 0}
					onChange={e => onChange(Number(e.target.value))}
				/>
			)
		case 'select':
			return (
				<TextField
					fullWidth
					size='small'
					select
					label={field.label}
					value={(value as string) ?? ''}
					onChange={e => onChange(e.target.value)}
				>
					{field.options?.map(o => (
						<MenuItem key={o} value={o}>
							{o}
						</MenuItem>
					))}
				</TextField>
			)
		case 'textarea':
			return (
				<TextField
					fullWidth
					size='small'
					multiline
					minRows={2}
					label={field.label}
					value={(value as string) ?? ''}
					onChange={e => onChange(e.target.value)}
				/>
			)
		case 'links':
			return <LinksField label={field.label} value={value} onChange={onChange} />
		default:
			return (
				<TextField
					fullWidth
					size='small'
					label={field.label}
					value={(value as string) ?? ''}
					onChange={e => onChange(e.target.value)}
				/>
			)
	}
}