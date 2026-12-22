import { useState, type MouseEvent } from 'react'
import {
	Box,
	Button,
	Chip,
	IconButton,
	Menu,
	MenuItem,
	Paper,
	Stack,
	Switch,
	TextField,
	Tooltip,
	Typography,
} from '@mui/material'
import { ChevronDownIcon, ChevronUpIcon, GripVerticalIcon, PlusIcon, Trash2Icon, UngroupIcon } from 'lucide-mui'

import type { BrickLevel, BrickSpec, FieldSpec } from '@/features/templates/types/brick'
import type { BlockTheme, TemplateBlock } from '@/features/templates/types/template'
import { ParamField, ColorField } from './Inputs/ParamField'
import { createBlock } from '../utils/blocks'

interface BlockEditorProps {
	block: TemplateBlock
	bricks: BrickSpec[]
	bricksByName: Map<string, BrickSpec>
	fields: FieldSpec[]
	mode: BrickLevel
	depth?: number
	onChange: (block: TemplateBlock) => void
	onRemove?: () => void
	onMoveUp?: () => void
	onMoveDown?: () => void
	onUngroup?: () => void
	ungrouping?: boolean
}

const THEME_COLOR_FIELDS: { key: keyof BlockTheme; label: string }[] = [
	{ key: 'accentColor', label: 'Акцент' },
	{ key: 'dividerColor', label: 'Разделитель' },
	{ key: 'surfaceBg', label: 'Фон блока' },
	{ key: 'cellBg', label: 'Фон ячеек' },
	{ key: 'borderColor', label: 'Рамка' },
	{ key: 'textColor', label: 'Текст' },
	{ key: 'mutedColor', label: 'Приглушённый' },
	{ key: 'linkColor', label: 'Ссылки' },
]

export const BlockEditor = ({
	block,
	bricks,
	bricksByName,
	fields,
	mode,
	depth = 0,
	onChange,
	onRemove,
	onMoveUp,
	onMoveDown,
	onUngroup,
	ungrouping,
}: BlockEditorProps) => {
	const spec = bricksByName.get(block.brick)
	const isContainer = spec?.name === 'twoColumns'
	const columns = block.columns ?? [[], []]

	const setConfigValue = (name: string, value: unknown) => {
		const config = { ...(block.config ?? {}) }
		if (value === undefined) delete config[name]
		else config[name] = value
		onChange({ ...block, config })
	}

	const setThemeValue = (key: keyof BlockTheme, value: string | number | undefined) => {
		const theme = { ...(block.theme ?? {}) }
		if (value === undefined || value === '') delete theme[key]
		else (theme as Record<string, unknown>)[key] = value
		onChange({ ...block, theme: Object.keys(theme).length ? (theme as BlockTheme) : undefined })
	}

	const setColumn = (colIndex: number, colBlocks: TemplateBlock[]) => {
		onChange({ ...block, columns: columns.map((col, i) => (i === colIndex ? colBlocks : col)) })
	}

	return (
		<Paper variant='outlined' sx={{ p: 1.5, bgcolor: depth > 0 ? 'background.default' : 'background.paper' }}>
			<Stack spacing={1.5}>
				<Stack direction='row' spacing={0.5} sx={{ alignItems: 'center' }}>
					<GripVerticalIcon sx={{ fontSize: 18, color: 'text.secondary' }} />
					<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
						{spec?.title ?? block.brick}
					</Typography>
					{spec && (
						<Chip
							size='small'
							variant='outlined'
							label={spec.level === 'simple' ? 'Готовый блок' : 'Кирпичик'}
						/>
					)}
					<Box sx={{ flexGrow: 1 }} />
					{onMoveUp && (
						<Tooltip title='Выше'>
							<span>
								<IconButton size='small' onClick={onMoveUp}>
									<ChevronUpIcon sx={{ fontSize: 18 }} />
								</IconButton>
							</span>
						</Tooltip>
					)}
					{onMoveDown && (
						<Tooltip title='Ниже'>
							<span>
								<IconButton size='small' onClick={onMoveDown}>
									<ChevronDownIcon sx={{ fontSize: 18 }} />
								</IconButton>
							</span>
						</Tooltip>
					)}
					{onUngroup && (
						<Tooltip title='Разгруппировать в кирпичики'>
							<span>
								<IconButton size='small' onClick={onUngroup} disabled={ungrouping}>
									<UngroupIcon sx={{ fontSize: 18 }} />
								</IconButton>
							</span>
						</Tooltip>
					)}
					<Tooltip title={block.enabled ? 'Включён' : 'Выключён'}>
						<Switch
							size='small'
							checked={block.enabled}
							onChange={e => onChange({ ...block, enabled: e.target.checked })}
						/>
					</Tooltip>
					{onRemove && (
						<Tooltip title='Удалить блок'>
							<IconButton size='small' color='error' onClick={onRemove}>
								<Trash2Icon sx={{ fontSize: 18 }} />
							</IconButton>
						</Tooltip>
					)}
				</Stack>

				{!spec && (
					<Typography variant='body2' color='error'>
						Неизвестный кирпичик: этого блока нет в каталоге бэкенда, при сохранении шаблон не пройдёт
						валидацию.
					</Typography>
				)}

				{spec &&
					spec.params.map(param => (
						<ParamField
							key={param.name}
							spec={param}
							value={block.config?.[param.name]}
							fields={fields}
							onChange={value => setConfigValue(param.name, value)}
						/>
					))}

				{isContainer && (
					<Box
						sx={{
							display: 'grid',
							gridTemplateColumns: { xs: '1fr', sm: `repeat(${columns.length}, 1fr)` },
							gap: 1.5,
						}}
					>
						{columns.map((col, colIndex) => (
							<Stack key={colIndex} spacing={1.5}>
								<Typography variant='caption' color='text.secondary' sx={{ fontWeight: 600 }}>
									Колонка {colIndex + 1}
								</Typography>
								{col.map((child, childIndex) => (
									<BlockEditor
										key={child.instanceId}
										block={child}
										bricks={bricks}
										bricksByName={bricksByName}
										fields={fields}
										mode={mode}
										depth={depth + 1}
										onChange={next =>
											setColumn(
												colIndex,
												col.map((c, i) => (i === childIndex ? next : c)),
											)
										}
										onRemove={() =>
											setColumn(
												colIndex,
												col.filter((_, i) => i !== childIndex),
											)
										}
										onMoveUp={
											childIndex > 0
												? () =>
														moveInColumn(col, childIndex, -1, next =>
															setColumn(colIndex, next),
														)
												: undefined
										}
										onMoveDown={
											childIndex < col.length - 1
												? () =>
														moveInColumn(col, childIndex, 1, next =>
															setColumn(colIndex, next),
														)
												: undefined
										}
										onUngroup={child.brick === 'identityCard' ? () => undefined : undefined}
									/>
								))}
								<AddToColumnButton
									bricks={bricks}
									onAdd={spec => setColumn(colIndex, [...col, createBlock(spec)])}
								/>
							</Stack>
						))}
					</Box>
				)}

				{mode === 'advanced' && (
					<Stack spacing={1}>
						<Stack direction='row' sx={{ alignItems: 'center' }}>
							<Typography variant='subtitle2'>Тема блока</Typography>
							{block.theme && Object.keys(block.theme).length > 0 && (
								<Button size='small' onClick={() => onChange({ ...block, theme: undefined })}>
									Сбросить
								</Button>
							)}
						</Stack>
						<Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: 'repeat(3, 1fr)' }, gap: 1 }}>
							{THEME_COLOR_FIELDS.map(({ key, label }) => (
								<ColorField
									key={key}
									label={label}
									value={typeof block.theme?.[key] === 'string' ? (block.theme[key] as string) : ''}
									onChange={value =>
										setThemeValue(key, typeof value === 'string' ? value : undefined)
									}
								/>
							))}
							<TextField
								size='small'
								type='number'
								label='Шаг (px)'
								placeholder='12'
								value={block.theme?.spacingPx ?? ''}
								onChange={e =>
									setThemeValue(
										'spacingPx',
										e.target.value === '' ? undefined : Number(e.target.value),
									)
								}
							/>
						</Box>
					</Stack>
				)}
			</Stack>
		</Paper>
	)
}

const moveInColumn = (col: TemplateBlock[], index: number, dir: -1 | 1, apply: (next: TemplateBlock[]) => void) => {
	const next = [...col]
	const target = index + dir
	;[next[index], next[target]] = [next[target], next[index]]
	apply(next)
}

interface AddToColumnButtonProps {
	bricks: BrickSpec[]
	onAdd: (spec: BrickSpec) => void
}

const AddToColumnButton = ({ bricks, onAdd }: AddToColumnButtonProps) => {
	const [anchor, setAnchor] = useState<HTMLElement | null>(null)
	const eligible = bricks.filter(b => b.kind === 'row' || (b.kind === 'standalone_block' && b.name !== 'twoColumns'))

	return (
		<>
			<Button
				size='small'
				variant='outlined'
				startIcon={<PlusIcon sx={{ fontSize: 16 }} />}
				onClick={(e: MouseEvent<HTMLElement>) => setAnchor(e.currentTarget)}
			>
				Добавить в колонку
			</Button>
			<Menu
				anchorEl={anchor}
				open={Boolean(anchor)}
				onClose={() => setAnchor(null)}
				slotProps={{ paper: { sx: { maxHeight: 320 } } }}
			>
				{eligible.map(spec => (
					<MenuItem
						key={spec.name}
						onClick={() => {
							onAdd(spec)
							setAnchor(null)
						}}
					>
						{spec.title}
					</MenuItem>
				))}
			</Menu>
		</>
	)
}
