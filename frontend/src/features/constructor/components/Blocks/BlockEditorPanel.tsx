import { type FC } from 'react'
import { Box, Button, Chip, FormControlLabel, Stack, Switch, TextField, Typography } from '@mui/material'
import { ArrowLeftIcon, PlusIcon, UngroupIcon } from 'lucide-mui'

import type { BrickLevel, BrickSpec, FieldSpec } from '@/features/templates/types/brick'
import type { BlockTheme, TemplateBlock } from '@/features/templates/types/template'
import { ParamField, ColorField } from '@/features/constructor/components/Inputs/ParamField'
import { exactFieldKey } from '@/features/constructor/components/Inputs/FieldRefTextField'
import { useDialog } from '@/features/dialog/useDialog'

interface Props {
	block: TemplateBlock
	/** Цепочка предков включая сам блок последним (breadcrumbs). */
	path: TemplateBlock[]
	bricksByName: Map<string, BrickSpec>
	fields: FieldSpec[]
	mode: BrickLevel
	onChange: (block: TemplateBlock) => void
	onBack: () => void
	onSelect: (instanceId: string) => void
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

const titleOf = (block: TemplateBlock, byName: Map<string, BrickSpec>) => byName.get(block.brick)?.title ?? block.brick

// Панель редактора одного выбранного блока: заменяет дерево в левой колонке
// (кнопка «назад» + breadcrumbs по предкам). Поля строятся по BrickSpec
// каталога бэка через ParamField; тема блока — только в advanced.
export const BlockEditorPanel: FC<Props> = ({
	block,
	path,
	bricksByName,
	fields,
	mode,
	onChange,
	onBack,
	onSelect,
	onUngroup,
	ungrouping,
}) => {
	const blockForm = useDialog('blockForm')
	const spec = bricksByName.get(block.brick)
	const isContainer = block.brick === 'twoColumns'
	const columns = block.columns ?? []

	const setConfigValue = (name: string, value: unknown) => {
		const config = { ...(block.config ?? {}) }
		if (value === undefined) delete config[name]
		else config[name] = value
		// kvRow: при привязке значения к полю короткая подпись (emailLabel,
		// иначе label поля) сама встаёт в label строки, если она пустая.
		if (block.brick === 'kvRow' && name === 'value' && typeof value === 'string') {
			const key = exactFieldKey(value)
			const label = config.label
			if (key && !(typeof label === 'string' && label.trim())) {
				const field = fields.find(f => f.key === key)
				if (field) config.label = field.emailLabel ?? field.label
			}
		}
		onChange({ ...block, config })
	}

	const setThemeValue = (key: keyof BlockTheme, value: string | number | undefined) => {
		const theme = { ...(block.theme ?? {}) }
		if (value === undefined || value === '') delete theme[key]
		else (theme as Record<string, unknown>)[key] = value
		onChange({ ...block, theme: Object.keys(theme).length ? (theme as BlockTheme) : undefined })
	}

	return (
		<Stack spacing={1.5}>
			<Button
				size='small'
				startIcon={<ArrowLeftIcon sx={{ fontSize: 16 }} />}
				onClick={onBack}
				sx={{ alignSelf: 'flex-start' }}
			>
				К составу
			</Button>

			{path.length > 1 && (
				<Stack direction='row' spacing={0.5} sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
					{path.slice(0, -1).map(ancestor => (
						<Stack key={ancestor.instanceId} direction='row' spacing={0.5} sx={{ alignItems: 'center' }}>
							<Button size='small' onClick={() => onSelect(ancestor.instanceId)}>
								{titleOf(ancestor, bricksByName)}
							</Button>
							<Typography variant='caption' color='text.secondary'>
								›
							</Typography>
						</Stack>
					))}
					<Typography variant='body2' sx={{ fontWeight: 600 }}>
						{titleOf(block, bricksByName)}
					</Typography>
				</Stack>
			)}

			<Stack direction='row' spacing={1.5} sx={{ alignItems: 'center' }}>
				<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
					{titleOf(block, bricksByName)}
				</Typography>
				{spec && (
					<Chip
						size='small'
						variant='outlined'
						label={spec.level === 'simple' ? 'Готовый блок' : 'Кирпичик'}
					/>
				)}
			</Stack>

			{!spec && (
				<Typography variant='body2' color='error'>
					Неизвестный кирпичик: этого блока нет в каталоге бэкенда, при сохранении шаблон не пройдёт
					валидацию.
				</Typography>
			)}

			<FormControlLabel
				control={
					<Switch checked={block.enabled} onChange={e => onChange({ ...block, enabled: e.target.checked })} />
				}
				label='Показывать в подписи'
			/>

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
				<Stack spacing={1.5}>
					{columns.map((col, colIndex) => (
						<Stack key={colIndex} spacing={0.75}>
							<Typography variant='caption' color='text.secondary' sx={{ fontWeight: 600 }}>
								Колонка {colIndex + 1}
							</Typography>
							{col.length === 0 ? (
								<Typography variant='body2' color='text.secondary'>
									Пусто
								</Typography>
							) : (
								col.map(child => (
									<Button
										key={child.instanceId}
										variant='outlined'
										size='small'
										onClick={() => onSelect(child.instanceId)}
										sx={{ justifyContent: 'flex-start', textTransform: 'none' }}
									>
										{titleOf(child, bricksByName)}
									</Button>
								))
							)}
							{mode === 'advanced' && (
								<Button
									size='small'
									variant='outlined'
									startIcon={<PlusIcon sx={{ fontSize: 16 }} />}
									onClick={() =>
										blockForm.open({ parentInstanceId: block.instanceId, columnIndex: colIndex })
									}
									sx={{ borderStyle: 'dashed', alignSelf: 'flex-start' }}
								>
									Добавить в колонку {colIndex + 1}
								</Button>
							)}
						</Stack>
					))}
				</Stack>
			)}

			{mode === 'advanced' && block.brick === 'identityCard' && onUngroup && (
				<Stack spacing={0.5} sx={{ pt: 1 }}>
					<Button
						variant='outlined'
						startIcon={<UngroupIcon sx={{ fontSize: 16 }} />}
						onClick={onUngroup}
						disabled={ungrouping}
					>
						Разобрать на части
					</Button>
					<Typography variant='caption' color='text.secondary'>
						Блок станет набором кирпичиков и перестанет обновляться вместе с готовым блоком.
					</Typography>
				</Stack>
			)}

			{mode === 'advanced' && (
				<Stack spacing={1} sx={{ pt: 1 }}>
					<Stack direction='row' spacing={1} sx={{ alignItems: 'center' }}>
						<Typography variant='subtitle2'>Тема блока</Typography>
						{block.theme && Object.keys(block.theme).length > 0 && (
							<Button size='small' onClick={() => onChange({ ...block, theme: undefined })}>
								Сбросить
							</Button>
						)}
					</Stack>
					<Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 1 }}>
						{THEME_COLOR_FIELDS.map(({ key, label }) => (
							<ColorField
								key={key}
								label={label}
								value={typeof block.theme?.[key] === 'string' ? (block.theme[key] as string) : ''}
								onChange={value => setThemeValue(key, typeof value === 'string' ? value : undefined)}
							/>
						))}
						<TextField
							size='small'
							type='number'
							label='Шаг (px)'
							placeholder='12'
							value={block.theme?.spacingPx ?? ''}
							onChange={e =>
								setThemeValue('spacingPx', e.target.value === '' ? undefined : Number(e.target.value))
							}
						/>
					</Box>
				</Stack>
			)}
		</Stack>
	)
}
