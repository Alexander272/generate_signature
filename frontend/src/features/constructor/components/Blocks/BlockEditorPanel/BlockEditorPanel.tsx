import { type FC } from 'react'
import { Button, Stack, Typography } from '@mui/material'
import { ChevronRightIcon, PlusIcon, UngroupIcon } from 'lucide-mui'

import type { BrickLevel, BrickSpec, FieldSpec } from '@/features/templates/types/brick'
import type { BlockTheme, TemplateBlock } from '@/features/templates/types/template'
import { ParamField } from '@/features/constructor/components/Inputs/ParamField'
import { ThemeEditor } from '../ThemeEditor'
import { exactFieldKey } from '@/features/constructor/components/Inputs/FieldRefTextField'
import { useDialog } from '@/features/dialog/useDialog'
import { titleOf, BlockEditorHeader } from './BlockEditorHeader'

interface Props {
	block: TemplateBlock
	/** Цепочка предков включая сам блок последним (breadcrumbs). */
	path: TemplateBlock[]
	bricksByName: Map<string, BrickSpec>
	fields: FieldSpec[]
	/** Дефолтная тема бэка: фактические значения полей, не заданных у блока. */
	themeDefaults?: BlockTheme
	mode: BrickLevel
	onChange: (block: TemplateBlock) => void
	onBack: () => void
	onSelect: (instanceId: string) => void
	onUngroup?: () => void
	ungrouping?: boolean
}

// Панель редактора одного выбранного блока: заменяет дерево в левой колонке
// (кнопка «назад» + breadcrumbs по предкам). Поля строятся по BrickSpec
// каталога бэка через ParamField; тема блока — только в advanced.
export const BlockEditorPanel: FC<Props> = ({
	block,
	path,
	bricksByName,
	fields,
	themeDefaults,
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

	return (
		<Stack>
			<BlockEditorHeader
				block={block}
				path={path}
				bricksByName={bricksByName}
				onChange={onChange}
				onBack={onBack}
				onSelect={onSelect}
			/>

			<Stack spacing={1.5} sx={{ padding: 2 }}>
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
											fullWidth
											onClick={() => onSelect(child.instanceId)}
											endIcon={<ChevronRightIcon sx={{ fontSize: 16, color: 'text.disabled' }} />}
											sx={{
												justifyContent: 'space-between',
												textTransform: 'none',
												color: child.enabled ? 'text.primary' : 'text.disabled',
												borderColor: 'divider',
												bgcolor: 'background.paper',
												px: 1.25,
												py: 0.75,
											}}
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
											blockForm.open({
												parentInstanceId: block.instanceId,
												columnIndex: colIndex,
											})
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

				{/* Расширенные настройки: только поля темы, которые рендер этого
			    кирпича реально использует (spec.themeFields с бэка). */}
				{mode === 'advanced' && spec && (spec.themeFields?.length ?? 0) > 0 && (
					<ThemeEditor
						key={block.instanceId}
						theme={block.theme}
						relevantFields={spec.themeFields ?? []}
						themeDefaults={themeDefaults}
						ancestorThemes={path.slice(0, -1).flatMap(ancestor => (ancestor.theme ? [ancestor.theme] : []))}
						spacingLabel={
							block.brick === 'spacerRow'
								? 'Высота отступа (px)'
								: block.brick === 'identityCard' || block.brick === 'twoColumns'
									? 'Отступ между колонками (×2, px)'
									: undefined
						}
						onChange={theme => onChange({ ...block, theme })}
					/>
				)}
			</Stack>
		</Stack>
	)
}
