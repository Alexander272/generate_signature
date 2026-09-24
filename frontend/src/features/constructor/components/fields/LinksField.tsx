import { Box, Button, IconButton, Stack, TextField, Typography } from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import DeleteIcon from '@mui/icons-material/Delete'

type Props = {
	label: string
	value: unknown
	onChange: (value: unknown) => void
}

export const LinksField = ({ label, value, onChange }: Props) => {
	const items = Array.isArray(value) ? (value as Array<{ label?: string; link?: string }>) : []

	const update = (index: number, attr: 'label' | 'link', v: string) => {
		const next = items.map((item, i) => (i === index ? { ...item, [attr]: v } : item))
		onChange(next)
	}

	const add = () => {
		onChange([...items, { label: '', link: '' }])
	}

	const remove = (index: number) => {
		onChange(items.filter((_, i) => i !== index))
	}

	return (
		<Box>
			<Stack direction={'row'} justifyContent={'space-between'} alignItems={'center'} mb={1}>
				<Typography variant='subtitle2' color='text.secondary'>
					{label}
				</Typography>
				<Button size='small' startIcon={<AddIcon />} onClick={add}>
					Добавить
				</Button>
			</Stack>
			{items.length === 0 && (
				<Typography variant='caption' color='text.disabled'>
					Нет элементов
				</Typography>
			)}
			<Stack spacing={1}>
				{items.map((item, i) => (
					<Stack key={i} direction={'row'} spacing={1} alignItems={'center'}>
						<TextField
							size='small'
							value={item.label ?? ''}
							onChange={e => update(i, 'label', e.target.value)}
							placeholder='Текст'
						/>
						<TextField
							size='small'
							value={item.link ?? ''}
							onChange={e => update(i, 'link', e.target.value)}
							placeholder='Ссылка'
						/>
						<IconButton size='small' onClick={() => remove(i)}>
							<DeleteIcon fontSize='small' />
						</IconButton>
					</Stack>
				))}
			</Stack>
		</Box>
	)
}