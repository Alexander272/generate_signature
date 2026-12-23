import { useEffect, useMemo, useState, type FC } from 'react'
import { Box, Button, Chip, CircularProgress, Divider, Stack, TextField, Typography } from '@mui/material'
import { ChevronRightIcon, SearchIcon } from 'lucide-mui'

import { Dialog } from '@/components/Dialogs/Dialog'
import { SignatureFrame } from '@/components/SignaturePreview/SignatureFrame'
import { useSignaturePreview } from '@/hooks/useSignaturePreview'
import { useDialog } from '@/features/dialog/useDialog'
import type { BlockFormContext } from '@/features/dialog/dialogSlice'
import { usePreviewBlocksMutation } from '@/features/templates/api/templateApiSlice'
import type { BrickLevel, BrickSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { createBlock } from '@/features/constructor/utils/blocks'
import { previewBlockFor } from './preview'

interface Props {
	bricks: BrickSpec[]
	mode: BrickLevel
	/** Добавить созданный блок в target (корень или колонка из контекста диалога). */
	onAdd: (block: TemplateBlock, target: BlockFormContext) => void
}

// Библиотека блоков (вариант 'blockForm' в dialogSlice): master-detail —
// слева поиск и сгруппированный список каталога, справа описание и живое
// превью выбранного блока с бэка (POST /preview с демо-значениями бэка).
// Фильтр по контексту открытия и режиму редактора: в колонку
// (parentInstanceId задан) — только кирпичики-строки; в корень — в simple
// только блоки уровня simple, в advanced всё, что каталог даёт.
export const BlockDialog: FC<Props> = ({ bricks, mode, onAdd }) => {
	const { isOpen, context, close } = useDialog('blockForm')
	const [query, setQuery] = useState('')
	const [selectedName, setSelectedName] = useState<string | null>(null)

	// Новое открытие — с чистого поиска и первого блока списка.
	useEffect(() => {
		if (isOpen) {
			setQuery('')
			setSelectedName(null)
		}
	}, [isOpen])

	const inColumn = context?.parentInstanceId !== undefined
	const eligible = useMemo(
		() =>
			bricks.filter(brick => {
				if (inColumn) return brick.kind === 'row'
				if (mode === 'simple') return brick.level === 'simple'
				return true
			}),
		[bricks, inColumn, mode],
	)

	const filtered = useMemo(() => {
		const q = query.trim().toLowerCase()
		if (!q) return eligible
		return eligible.filter(
			brick => brick.title.toLowerCase().includes(q) || brick.description.toLowerCase().includes(q),
		)
	}, [eligible, query])

	// Выбранный не из отфильтрованных (поиск сузил список) — первый в списке.
	const selected = filtered.find(brick => brick.name === selectedName) ?? filtered[0]

	const groups = useMemo(
		() =>
			(
				[
					{ level: 'simple' as const, label: 'Готовые блоки' },
					{ level: 'advanced' as const, label: 'Кирпичики' },
				] as const
			)
				.map(group => ({ ...group, items: filtered.filter(brick => brick.level === group.level) }))
				.filter(group => group.items.length > 0),
		[filtered],
	)

	const title = inColumn ? `Добавить в колонку ${(context?.columnIndex ?? 0) + 1}` : 'Добавить блок'

	const handlePick = (spec: BrickSpec) => {
		onAdd(createBlock(spec), context ?? {})
		close()
	}

	// Живое превью справа: рендер дефолтного блока выбранной спецификации
	// с бэка (демо-значения полей подмешивает /preview на бэке).
	const [previewBlocks] = usePreviewBlocksMutation()
	const previewInput = useMemo(
		() => (isOpen && selected ? { blocks: [previewBlockFor(selected)] } : null),
		[isOpen, selected],
	)
	const { html, error, loading } = useSignaturePreview(
		previewInput,
		input => previewBlocks({ blocks: input.blocks }).unwrap(),
		{ debounceMs: 250 },
	)

	const renderItem = (spec: BrickSpec) => {
		const isSelected = selected?.name === spec.name
		return (
			<Box
				key={spec.name}
				onClick={() => setSelectedName(spec.name)}
				onDoubleClick={() => handlePick(spec)}
				sx={theme => ({
					display: 'flex',
					alignItems: 'center',
					justifyContent: 'space-between',
					gap: 1,
					px: 1.25,
					py: 0.75,
					borderRadius: `${2 * +theme.shape.borderRadius}px`,
					cursor: 'pointer',
					userSelect: 'none',
					bgcolor: isSelected ? 'primary.light' : 'transparent',
					'&:hover': { bgcolor: isSelected ? 'primary.light' : 'action.hover' },
				})}
			>
				<Typography variant='body2' noWrap sx={{ fontWeight: isSelected ? 500 : 400, minWidth: 0 }}>
					{spec.title}
				</Typography>
				<ChevronRightIcon
					sx={{
						fontSize: 16,
						flexShrink: 0,
						color: 'primary.main',
						opacity: isSelected ? 1 : 0,
					}}
				/>
			</Box>
		)
	}

	return (
		<Dialog
			open={isOpen}
			onClose={close}
			title={title}
			maxWidth='lg'
			body={
				eligible.length === 0 ? (
					<Typography color='text.secondary'>Нет доступных блоков</Typography>
				) : (
					<Stack
						direction='row'
						spacing={2}
						divider={<Divider flexItem orientation='vertical' />}
						sx={{ alignItems: 'stretch' }}
					>
						{/* Левая колонка: поиск и список */}
						<Stack
							spacing={1}
							sx={{
								width: { xs: 200, sm: 280 },
								flexShrink: 0,
								minWidth: 0,
							}}
						>
							<TextField
								size='small'
								fullWidth
								placeholder='Найти блок...'
								value={query}
								onChange={e => setQuery(e.target.value)}
								onKeyDown={e => {
									if (e.key === 'Enter' && selected) handlePick(selected)
								}}
								slotProps={{
									input: {
										startAdornment: (
											<SearchIcon sx={{ fontSize: 18, color: 'text.secondary', mr: 1 }} />
										),
									},
								}}
							/>
							<Divider flexItem />

							<Box sx={{ overflowY: 'auto', maxHeight: 440, pr: 0.5 }}>
								{filtered.length === 0 ? (
									<Typography variant='body2' color='text.secondary' sx={{ p: 1 }}>
										Ничего не найдено
									</Typography>
								) : (
									groups.map(group => (
										<Stack key={group.level} spacing={0.25} sx={{ mb: 1 }}>
											<Typography
												variant='caption'
												color='text.secondary'
												sx={{
													textTransform: 'uppercase',
													letterSpacing: '0.04em',
													fontWeight: 600,
													px: 1.25,
													pt: 0.5,
												}}
											>
												{group.label}
											</Typography>
											{group.items.map(renderItem)}
										</Stack>
									))
								)}
							</Box>
						</Stack>

						{/* Правая колонка: описание и серверное превью */}
						<Stack spacing={1.5} sx={{ flexGrow: 1, minWidth: 0 }}>
							{selected ? (
								<>
									<Stack>
										<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
											{selected.title}
										</Typography>
										<Typography variant='body2' color='text.secondary'>
											{selected.description}
										</Typography>
									</Stack>

									<Box
										sx={{
											position: 'relative',
											border: '1px solid',
											borderColor: 'divider',
											borderRadius: 2,
											bgcolor: 'background.paper',
											p: 2,
											minHeight: 220,
										}}
									>
										<Chip
											size='small'
											label='Рендер с сервера'
											sx={{
												position: 'absolute',
												top: 8,
												right: 8,
												zIndex: 1,
												bgcolor: 'background.default',
											}}
										/>
										{loading && (
											<CircularProgress
												size={16}
												sx={{ position: 'absolute', top: 12, right: 150, zIndex: 1 }}
											/>
										)}
										<SignatureFrame
											html={html}
											bordered={false}
											height={260}
											emptyText={
												error ??
												'Превью пусто: для этого блока нужны обязательные параметры (напр. URL картинки) — после добавления они заполняются в редакторе.'
											}
										/>
									</Box>
								</>
							) : (
								<Typography color='text.secondary'>Выберите блок слева</Typography>
							)}
						</Stack>
					</Stack>
				)
			}
			actions={
				<>
					<Typography variant='caption' color='text.secondary'>
						Кликните дважды по блоку или нажмите «Добавить»
					</Typography>
					<Stack direction='row' spacing={1}>
						<Button onClick={close}>Отмена</Button>
						<Button
							variant='contained'
							disabled={!selected}
							onClick={() => selected && handlePick(selected)}
						>
							Добавить блок
						</Button>
					</Stack>
				</>
			}
		/>
	)
}
