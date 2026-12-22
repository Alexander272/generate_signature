import type { FC } from 'react'
import { Box, Button, Chip, Stack, Typography } from '@mui/material'

import { Dialog } from '@/components/Dialogs/Dialog'
import { useDialog } from '@/features/dialog/useDialog'
import type { BlockFormContext } from '@/features/dialog/dialogSlice'
import type { BrickLevel, BrickSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { createBlock } from '@/features/constructor/utils/blocks'

interface Props {
	bricks: BrickSpec[]
	mode: BrickLevel
	/** Добавить созданный блок в target (корень или колонка из контекста диалога). */
	onAdd: (block: TemplateBlock, target: BlockFormContext) => void
}

// Библиотека блоков (вариант 'blockForm' в dialogSlice): карточки каталога
// бэка, отфильтрованные по контексту открытия и режиму редактора.
// В колонку (parentInstanceId задан) — только кирпичики-строки; в корень —
// в simple только готовые блоки уровня simple, в advanced всё, что каталог даёт.
export const BlockDialog: FC<Props> = ({ bricks, mode, onAdd }) => {
	const { isOpen, context, close } = useDialog('blockForm')

	const inColumn = context?.parentInstanceId !== undefined
	const eligible = bricks.filter(brick => {
		if (inColumn) return brick.kind === 'row'
		if (mode === 'simple') return brick.level === 'simple'
		return true
	})

	const title = inColumn ? `Добавить в колонку ${(context?.columnIndex ?? 0) + 1}` : 'Добавить блок'

	const handlePick = (spec: BrickSpec) => {
		onAdd(createBlock(spec), context ?? {})
		close()
	}

	return (
		<Dialog
			open={isOpen}
			onClose={close}
			title={title}
			maxWidth='md'
			body={
				eligible.length === 0 ? (
					<Typography color='text.secondary'>Нет доступных блоков</Typography>
				) : (
					<Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1.5 }}>
						{eligible.map(spec => (
							<Button
								key={spec.name}
								variant='outlined'
								onClick={() => handlePick(spec)}
								sx={{ justifyContent: 'flex-start', textTransform: 'none', p: 1.5, minHeight: 72 }}
							>
								<Stack spacing={0.5} sx={{ alignItems: 'flex-start', textAlign: 'left' }}>
									<Stack direction='row' spacing={1} sx={{ alignItems: 'center' }}>
										<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
											{spec.title}
										</Typography>
										<Chip
											size='small'
											variant='outlined'
											label={spec.level === 'simple' ? 'Готовый блок' : 'Кирпичик'}
										/>
									</Stack>
									<Typography variant='caption' color='text.secondary'>
										{spec.description}
									</Typography>
								</Stack>
							</Button>
						))}
					</Box>
				)
			}
			actions={<Button onClick={close}>Закрыть</Button>}
		/>
	)
}
