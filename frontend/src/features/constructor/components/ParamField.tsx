import { useState, type MouseEvent } from 'react'
import {
	Box,
	Button,
	IconButton,
	InputAdornment,
	Menu,
	MenuItem,
	Stack,
	TextField,
	Tooltip,
	Typography,
} from '@mui/material'
import { DatabaseIcon, PlusIcon, Trash2Icon, XIcon } from 'lucide-mui'

import type { FieldSpec, ParamSpec } from '@/features/templates/types/brick'

interface ParamFieldProps {
	spec: ParamSpec
	value: unknown
	fields: FieldSpec[]
	onChange: (value: unknown) => void
}

// Поле параметра кирпичика по его спецификации. Для строковых параметров
// с allowFieldRef / типа field_ref доступен пикер привязки к полю данных:
// выбранное поле пишется в конфиг как "{{ключ}}" и разрешается бэкендом.
export const ParamField = ({ spec, value, fields, onChange }: ParamFieldProps) => {
	return (
		<Stack spacing={0.5}>
			<Typography variant='caption' color='text.secondary'>
				{spec.label}
				{spec.required ? ' *' : ''}
			</Typography>

			{spec.type === 'items' ? (
				<ItemsEditor spec={spec} value={value} onChange={onChange} />
			) : spec.type === 'int' ? (
				<TextField
					size='small'
					type='number'
					fullWidth
					placeholder={spec.placeholder}
					value={typeof value === 'number' ? value : ''}
					onChange={e => onChange(e.target.value === '' ? undefined : Number(e.target.value))}
				/>
			) : spec.type === 'color' ? (
				<ColorField value={typeof value === 'string' ? value : ''} placeholder={spec.placeholder} onChange={onChange} />
			) : (
				<FieldRefTextField
					value={typeof value === 'string' ? value : ''}
					placeholder={spec.placeholder}
					allowFieldRef={spec.allowFieldRef || spec.type === 'field_ref'}
					fields={fields}
					onChange={onChange}
				/>
			)}

			{spec.help && (
				<Typography variant='caption' color='text.secondary'>
					{spec.help}
				</Typography>
			)}
		</Stack>
	)
}

const exactFieldKey = (value: string): string | null => {
	const match = value.match(/^\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}$/)
	return match ? match[1] : null
}

interface FieldRefTextFieldProps {
	value: string
	placeholder?: string
	allowFieldRef: boolean
	fields: FieldSpec[]
	onChange: (value: string) => void
}

const FieldRefTextField = ({ value, placeholder, allowFieldRef, fields, onChange }: FieldRefTextFieldProps) => {
	const [anchor, setAnchor] = useState<HTMLElement | null>(null)
	const boundKey = exactFieldKey(value)
	const boundField = boundKey ? fields.find(f => f.key === boundKey) : undefined

	const openMenu = (e: MouseEvent<HTMLElement>) => setAnchor(e.currentTarget)
	const closeMenu = () => setAnchor(null)

	const fieldMenu = (
		<Menu anchorEl={anchor} open={Boolean(anchor)} onClose={closeMenu} slotProps={{ paper: { sx: { maxHeight: 320 } } }}>
			{fields.map(field => (
				<MenuItem
					key={field.key}
					selected={field.key === boundKey}
					onClick={() => {
						onChange(`{{${field.key}}}`)
						closeMenu()
					}}
				>
					<Stack spacing={0}>
						<Typography variant='body2'>{field.label}</Typography>
						<Typography variant='caption' color='text.secondary'>
							{field.key}
						</Typography>
					</Stack>
				</MenuItem>
			))}
			{fields.length === 0 && (
				<MenuItem disabled>Нет доступных полей</MenuItem>
			)}
		</Menu>
	)

	if (boundKey) {
		return (
			<>
				<Box
					sx={{
						display: 'flex',
						alignItems: 'center',
						gap: 1,
						border: '1px solid',
						borderColor: 'primary.main',
						borderRadius: 1.5,
						px: 1.5,
						py: 0.75,
						bgcolor: 'primary.light',
					}}
				>
					<DatabaseIcon sx={{ fontSize: 16, color: 'primary.main' }} />
					<Typography variant='body2' sx={{ fontWeight: 600 }}>
						{boundField?.label ?? boundKey}
					</Typography>
					<Typography variant='caption' color='text.secondary'>
						{boundKey}
					</Typography>
					<Box sx={{ flexGrow: 1 }} />
					<Tooltip title='Сменить поле'>
						<IconButton size='small' onClick={openMenu}>
							<DatabaseIcon sx={{ fontSize: 16 }} />
						</IconButton>
					</Tooltip>
					<Tooltip title='Отвязать, ввести текстом'>
						<IconButton size='small' onClick={() => onChange('')}>
							<XIcon sx={{ fontSize: 16 }} />
						</IconButton>
					</Tooltip>
				</Box>
				{fieldMenu}
			</>
		)
	}

	return (
		<>
			<TextField
				size='small'
				fullWidth
				placeholder={placeholder}
				value={value}
				onChange={e => onChange(e.target.value)}
				slotProps={{
					input: {
						endAdornment: allowFieldRef ? (
							<InputAdornment position='end'>
								<Tooltip title='Привязать к полю данных'>
									<IconButton size='small' onClick={openMenu}>
										<DatabaseIcon sx={{ fontSize: 16 }} />
									</IconButton>
								</Tooltip>
							</InputAdornment>
						) : null,
					},
				}}
			/>
			{fieldMenu}
		</>
	)
}

interface ColorFieldProps {
	value: string
	placeholder?: string
	label?: string
	onChange: (value: unknown) => void
}

const isHexColor = (v: string) => /^#[0-9a-fA-F]{6}$/.test(v)

export const ColorField = ({ value, placeholder, label, onChange }: ColorFieldProps) => (
	<TextField
		size='small'
		fullWidth
		label={label}
		placeholder={placeholder ?? '#000000'}
		value={value}
		onChange={e => onChange(e.target.value === '' ? undefined : e.target.value)}
		slotProps={{
			input: {
				startAdornment: (
					<InputAdornment position='start'>
						<input
							type='color'
							value={isHexColor(value) ? value : '#000000'}
							onChange={e => onChange(e.target.value)}
							style={{ width: 28, height: 28, border: 'none', padding: 0, background: 'none', cursor: 'pointer' }}
						/>
					</InputAdornment>
				),
			},
		}}
	/>
)

interface ItemsEditorProps {
	spec: ParamSpec
	value: unknown
	onChange: (value: unknown) => void
}

type ItemRecord = Record<string, unknown>

const ItemsEditor = ({ spec, value, onChange }: ItemsEditorProps) => {
	const items: ItemRecord[] = Array.isArray(value) ? (value as ItemRecord[]) : []
	const itemFields = spec.itemFields ?? [{ name: 'text', label: 'Текст', type: 'string' as const }]

	const setItem = (index: number, field: string, fieldValue: unknown) => {
		const next = items.map((item, i) => (i === index ? { ...item, [field]: fieldValue } : item))
		onChange(next)
	}

	return (
		<Stack spacing={1}>
			{items.map((item, i) => (
				<Stack key={i} spacing={1} sx={{ border: '1px solid', borderColor: 'divider', borderRadius: 1.5, p: 1.5 }}>
					<Stack direction='row' sx={{ alignItems: 'center' }}>
						<Typography variant='caption' color='text.secondary' sx={{ fontWeight: 600 }}>
							Элемент {i + 1}
						</Typography>
						<Box sx={{ flexGrow: 1 }} />
						<IconButton
							size='small'
							color='error'
							onClick={() => onChange(items.filter((_, x) => x !== i))}
						>
							<Trash2Icon sx={{ fontSize: 16 }} />
						</IconButton>
					</Stack>
					<Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: `repeat(${Math.min(itemFields.length, 3)}, 1fr)` }, gap: 1 }}>
						{itemFields.map(field => (
							<TextField
								key={field.name}
								size='small'
								label={field.label}
								placeholder={field.placeholder}
								value={typeof item[field.name] === 'string' ? item[field.name] : ''}
								onChange={e => setItem(i, field.name, e.target.value)}
							/>
						))}
					</Box>
				</Stack>
			))}
			<Button
				size='small'
				variant='outlined'
				startIcon={<PlusIcon sx={{ fontSize: 16 }} />}
				onClick={() =>
					onChange([
						...items,
						Object.fromEntries(itemFields.map(f => [f.name, ''])),
					])
				}
			>
				Добавить элемент
			</Button>
		</Stack>
	)
}
