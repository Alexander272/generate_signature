import { type ReactNode } from 'react'
import { Box, Button, IconButton, InputAdornment, Stack, TextField, Tooltip, Typography } from '@mui/material'
import { InfoIcon, PlusIcon, Trash2Icon } from 'lucide-mui'

import type { FieldSpec, ParamSpec } from '@/features/templates/types/brick'
import { MaskedField, SegmentedTemplateField } from './SegmentedTemplateField'
import { FieldRefTextField } from './FieldRefTextField'
import { FieldRefMaskedField } from './FieldRefMaskedField'
import { SwitchRefField } from './SwitchRefField'

interface ParamFieldProps {
	spec: ParamSpec
	value: unknown
	fields: FieldSpec[]
	onChange: (value: unknown) => void
}

// Поле параметра кирпичика по его спецификации. Для строковых параметров
// с allowFieldRef / типа field_ref доступен пикер привязки к полю данных:
// выбранное поле пишется в конфиг как "{{ключ}}" и разрешается бэкендом.
const renderControl = ({ spec, value, fields, onChange }: ParamFieldProps) => {
	const stringValue = typeof value === 'string' ? value : ''

	if (spec.template && spec.segments?.length) {
		return <SegmentedTemplateField spec={spec} value={value} onChange={onChange} fields={fields} />
	}

	if (spec.mask && spec.allowFieldRef) {
		return (
			<FieldRefMaskedField
				value={stringValue}
				mask={spec.mask}
				placeholder={spec.placeholder}
				allowFieldRef={spec.allowFieldRef || spec.type === 'field_ref'}
				fields={fields}
				onChange={onChange}
			/>
		)
	}
	if (spec.mask && !spec.allowFieldRef) {
		return <MaskedField value={stringValue} mask={spec.mask} placeholder={spec.placeholder} onChange={onChange} />
	}

	switch (spec.type) {
		case 'group':
			return <GroupEditor spec={spec} value={value} fields={fields} onChange={onChange} />

		case 'items':
			return <ItemsEditor spec={spec} value={value} onChange={onChange} />

		case 'int':
			return (
				<TextField
					size='small'
					type='number'
					fullWidth
					placeholder={spec.placeholder}
					value={typeof value === 'number' ? value : ''}
					onChange={e => onChange(e.target.value === '' ? undefined : Number(e.target.value))}
				/>
			)

		case 'color':
			return <ColorField value={stringValue} placeholder={spec.placeholder} onChange={onChange} />

		case 'bool':
			return <SwitchRefField spec={spec} value={value} fields={fields} onChange={onChange} />

		default:
			return (
				<FieldRefTextField
					value={stringValue}
					placeholder={spec.placeholder}
					multiline={spec.multiline}
					allowFieldRef={spec.allowFieldRef || spec.type === 'field_ref'}
					fields={fields}
					onChange={onChange}
				/>
			)
	}
}

export const ParamField = (props: ParamFieldProps) => {
	const { spec } = props

	// Bool рисуется инлайн «свитч + подпись» внутри renderControl —
	// верхняя caption-подпись для него не нужна (была бы дублем).
	if (spec.type === 'bool') {
		return renderControl(props)
	}

	return (
		<Stack spacing={0.5}>
			<Typography variant='caption' color='text.secondary'>
				{spec.label}
				{spec.required && ' *'}

				{spec.help && (
					<Tooltip title={spec.help}>
						<InfoIcon sx={{ fontSize: 12, ml: 0.5 }} />
					</Tooltip>
				)}
			</Typography>

			{renderControl(props)}
		</Stack>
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
							style={{
								width: 28,
								height: 28,
								border: 'none',
								padding: 0,
								background: 'none',
								cursor: 'pointer',
							}}
						/>
					</InputAdornment>
				),
			},
		}}
	/>
)

interface GroupEditorProps {
	spec: ParamSpec
	value: unknown
	fields: FieldSpec[]
	onChange: (value: unknown) => void
}

// Группа связанных полей (type='group'): значение — один объект
// {field: value}, рендерится вложенными ParamField в рамке (как карточка
// элемента в ItemsEditor, но без добавления/удаления и без массива).
// Рекурсия ParamField позволяет вкладывать группы и items друг в друга.
const GroupEditor = ({ spec, value, fields, onChange }: GroupEditorProps) => {
	const groupValue: Record<string, unknown> =
		value && typeof value === 'object' && !Array.isArray(value) ? (value as Record<string, unknown>) : {}

	const setField = (name: string, fieldValue: unknown) => onChange({ ...groupValue, [name]: fieldValue })

	// Подряд идущие bool-поля собираются в одну строку (несколько свитчей
	// рядом), остальные — на всю ширину как раньше.
	const rendered: ReactNode[] = []
	let boolRun: ParamSpec[] = []
	const flushBoolRun = () => {
		if (boolRun.length === 0) return
		const run = boolRun
		boolRun = []
		rendered.push(
			<Box key={`bools-${run[0].name}`} sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1 }}>
				{/* <Stack key={`bools-${run[0].name}`} direction='row' sx={{ flexWrap: 'wrap', gap: 1 }}> */}
				{run.map(field => (
					<ParamField
						key={field.name}
						spec={field}
						value={groupValue[field.name]}
						fields={fields}
						onChange={next => setField(field.name, next)}
					/>
				))}
				{/* </Stack> */}
			</Box>,
		)
	}
	for (const field of spec.fields ?? []) {
		if (field.type === 'bool') {
			boolRun.push(field)
			continue
		}
		flushBoolRun()
		rendered.push(
			<ParamField
				key={field.name}
				spec={field}
				value={groupValue[field.name]}
				fields={fields}
				onChange={next => setField(field.name, next)}
			/>,
		)
	}
	flushBoolRun()

	return (
		<Stack spacing={1} sx={{ border: '1px solid', borderColor: 'divider', borderRadius: 1.5, p: 1.5 }}>
			{rendered}
		</Stack>
	)
}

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
				<Stack
					key={i}
					spacing={1}
					sx={{ border: '1px solid', borderColor: 'divider', borderRadius: 1.5, p: 1.5 }}
				>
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
					<Box
						sx={{
							display: 'grid',
							gridTemplateColumns: { xs: '1fr', sm: `repeat(${Math.min(itemFields.length, 3)}, 1fr)` },
							gap: 1,
						}}
					>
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
				onClick={() => onChange([...items, Object.fromEntries(itemFields.map(f => [f.name, '']))])}
			>
				Добавить элемент
			</Button>
		</Stack>
	)
}
