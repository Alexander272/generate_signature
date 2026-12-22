import type { FC, ReactNode } from 'react'
import { Box, IconButton, Stack, Tooltip, Typography } from '@mui/material'
import { ChevronDownIcon, ChevronUpIcon, EyeIcon, EyeOffIcon, GripVerticalIcon, Trash2Icon } from 'lucide-mui'

import type { BrickSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { blockSummary } from './blockTree'

interface Props {
	block: TemplateBlock
	spec?: BrickSpec
	depth?: number
	selected: boolean
	canMoveUp: boolean
	canMoveDown: boolean
	onSelect: (instanceId: string) => void
	onToggleEnabled: (instanceId: string) => void
	onRemove: (instanceId: string) => void
	onMove: (instanceId: string, dir: -1 | 1) => void
	children?: ReactNode
}

// Строка дерева блоков (левая панель конструктора): название кирпичика,
// строка-сумма конфига, глаз enabled, удаление, сдвиг кнопками.
// Дочерние блоки колонок рендерит родитель (UsedBlocks) в children.
export const BlockTreeItem: FC<Props> = ({
	block,
	spec,
	depth = 0,
	selected,
	canMoveUp,
	canMoveDown,
	onSelect,
	onToggleEnabled,
	onRemove,
	onMove,
	children,
}) => {
	const summary = blockSummary(block, spec)

	return (
		<Stack spacing={0.5} sx={{ ml: depth * 2 }}>
			<Box
				onClick={() => onSelect(block.instanceId)}
				sx={{
					display: 'flex',
					alignItems: 'center',
					gap: 0.5,
					border: '1px solid',
					borderColor: selected ? 'primary.main' : 'divider',
					bgcolor: selected ? 'action.selected' : 'background.paper',
					borderRadius: 1.5,
					px: 1,
					py: 0.75,
					cursor: 'pointer',
					opacity: block.enabled ? 1 : 0.55,
					'&:hover': { borderColor: 'primary.main' },
				}}
			>
				<GripVerticalIcon sx={{ fontSize: 16, color: 'text.secondary', flexShrink: 0 }} />
				<Stack sx={{ flexGrow: 1, minWidth: 0 }}>
					<Typography variant='subtitle2' noWrap>
						{spec?.title ?? block.brick}
					</Typography>
					{summary && (
						<Typography variant='caption' color='text.secondary' noWrap>
							{summary}
						</Typography>
					)}
				</Stack>

				<Tooltip title='Выше'>
					<span>
						<IconButton
							size='small'
							disabled={!canMoveUp}
							onClick={e => {
								e.stopPropagation()
								onMove(block.instanceId, -1)
							}}
						>
							<ChevronUpIcon sx={{ fontSize: 16 }} />
						</IconButton>
					</span>
				</Tooltip>
				<Tooltip title='Ниже'>
					<span>
						<IconButton
							size='small'
							disabled={!canMoveDown}
							onClick={e => {
								e.stopPropagation()
								onMove(block.instanceId, 1)
							}}
						>
							<ChevronDownIcon sx={{ fontSize: 16 }} />
						</IconButton>
					</span>
				</Tooltip>

				<Tooltip title={block.enabled ? 'Скрыть из подписи' : 'Показывать в подписи'}>
					<IconButton
						size='small'
						onClick={e => {
							e.stopPropagation()
							onToggleEnabled(block.instanceId)
						}}
					>
						{block.enabled ? <EyeIcon sx={{ fontSize: 16 }} /> : <EyeOffIcon sx={{ fontSize: 16 }} />}
					</IconButton>
				</Tooltip>

				<Tooltip title='Удалить блок'>
					<IconButton
						size='small'
						color='error'
						onClick={e => {
							e.stopPropagation()
							onRemove(block.instanceId)
						}}
					>
						<Trash2Icon sx={{ fontSize: 16 }} />
					</IconButton>
				</Tooltip>
			</Box>

			{children}
		</Stack>
	)
}
