import { useEffect, useState, type FC, type ReactNode } from 'react'
import { Button, IconButton, Paper, Stack, Tooltip, Typography } from '@mui/material'
import { PlusIcon, Undo2Icon, XIcon } from 'lucide-mui'
import { toast } from 'react-toastify'

import type { IFetchError } from '@/app/types/error'
import type { BrickLevel, BrickSpec, FieldSpec } from '@/features/templates/types/brick'
import type { BlockTheme, TemplateBlock } from '@/features/templates/types/template'
import { useUngroupBlockMutation } from '@/features/templates/api/templateApiSlice'
import { useDialog } from '@/features/dialog/useDialog'
import { BlockEditorPanel } from './BlockEditorPanel/BlockEditorPanel'
import { BlockTreeItem } from './BlockTreeItem'
import {
	findBlock,
	findBlockPath,
	moveBlock,
	removeBlock,
	restoreBlock,
	updateBlock,
	type RemovedBlock,
} from './blockTree'

interface Props {
	blocks: TemplateBlock[]
	bricksByName: Map<string, BrickSpec>
	fields: FieldSpec[]
	/** Дефолтная тема бэка — для отображения фактических значений в редакторе темы. */
	themeDefaults?: BlockTheme
	mode: BrickLevel
	selectedId: string | null
	onBlocksChange: (blocks: TemplateBlock[]) => void
	onSelect: (instanceId: string | null) => void
}

const UNDO_TIMEOUT_MS = 8000

// Левая панель конструктора: дерево блоков либо (при выборе) панель
// редактора одного блока. Состояние блоков и выбора держит страница,
// здесь — только операции над деревом и undo удалений.
export const UsedBlocks: FC<Props> = ({
	blocks,
	bricksByName,
	fields,
	themeDefaults,
	mode,
	selectedId,
	onBlocksChange,
	onSelect,
}) => {
	const blockForm = useDialog('blockForm')
	const [ungroupBlock, { isLoading: ungrouping }] = useUngroupBlockMutation()
	const [removed, setRemoved] = useState<RemovedBlock | null>(null)

	// Undo-плашка живёт ограниченное время.
	useEffect(() => {
		if (!removed) return
		const timer = setTimeout(() => setRemoved(null), UNDO_TIMEOUT_MS)
		return () => clearTimeout(timer)
	}, [removed])

	const handleRemove = (instanceId: string) => {
		const { blocks: next, removed: snapshot } = removeBlock(blocks, instanceId)
		if (!snapshot) return
		onBlocksChange(next)
		if (selectedId && findBlock(next, selectedId) === undefined) onSelect(null)
		setRemoved(snapshot)
	}

	const handleRestore = () => {
		if (!removed) return
		onBlocksChange(restoreBlock(blocks, removed))
		setRemoved(null)
	}

	const handleUngroup = async (block: TemplateBlock) => {
		try {
			const tree = await ungroupBlock(block).unwrap()
			onBlocksChange(updateBlock(blocks, block.instanceId, () => tree.data))
			onSelect(null)
		} catch (err) {
			const fetchError = err as IFetchError
			toast.error(fetchError?.data?.message ?? 'Не удалось разгруппировать блок')
		}
	}

	const renderList = (list: TemplateBlock[], depth: number): ReactNode =>
		list.map((block, index) => {
			const showChildren = mode === 'advanced' && (block.columns?.length ?? 0) > 0
			return (
				<BlockTreeItem
					key={block.instanceId}
					block={block}
					spec={bricksByName.get(block.brick)}
					depth={depth}
					selected={selectedId === block.instanceId}
					canMoveUp={index > 0}
					canMoveDown={index < list.length - 1}
					onSelect={onSelect}
					onToggleEnabled={instanceId =>
						onBlocksChange(
							updateBlock(blocks, instanceId, current => ({ ...current, enabled: !current.enabled })),
						)
					}
					onRemove={handleRemove}
					onMove={(instanceId, dir) => onBlocksChange(moveBlock(blocks, instanceId, dir))}
				>
					{showChildren &&
						block.columns!.map((col, colIndex) => (
							<Stack key={colIndex} spacing={0.5}>
								{block.columns!.length > 1 && (
									<Typography
										variant='caption'
										color='text.secondary'
										sx={{ fontWeight: 600, ml: (depth + 1) * 2 }}
									>
										Колонка {colIndex + 1}
									</Typography>
								)}
								{renderList(col, depth + 1)}
							</Stack>
						))}
				</BlockTreeItem>
			)
		})

	const selectedBlock = selectedId ? findBlock(blocks, selectedId) : undefined

	return (
		<Paper
			variant='outlined'
			sx={{
				display: 'flex',
				flexDirection: 'column',
				flexBasis: '30%',
				minWidth: 280,
				maxHeight: 770,
				overflow: 'auto',
			}}
		>
			<Stack spacing={1}>
				{removed && (
					<Stack
						direction='row'
						spacing={1}
						sx={{
							alignItems: 'center',
							border: '1px solid',
							borderColor: 'divider',
							borderRadius: 1.5,
							m: 2,
							px: 1.5,
							py: 1,
							bgcolor: 'background.default',
						}}
					>
						<Typography variant='body2' sx={{ flexGrow: 1 }}>
							Удалено: {bricksByName.get(removed.block.brick)?.title ?? removed.block.brick}
						</Typography>
						<Button size='small' startIcon={<Undo2Icon sx={{ fontSize: 16 }} />} onClick={handleRestore}>
							Отменить
						</Button>
						<Tooltip title='Закрыть'>
							<IconButton size='small' onClick={() => setRemoved(null)}>
								<XIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>
					</Stack>
				)}

				{selectedBlock ? (
					<BlockEditorPanel
						key={selectedBlock.instanceId}
						block={selectedBlock}
						path={findBlockPath(blocks, selectedBlock.instanceId)}
						bricksByName={bricksByName}
						fields={fields}
						themeDefaults={themeDefaults}
						mode={mode}
						onChange={next => onBlocksChange(updateBlock(blocks, next.instanceId, () => next))}
						onBack={() => onSelect(null)}
						onSelect={onSelect}
						onUngroup={
							selectedBlock.brick === 'identityCard' ? () => handleUngroup(selectedBlock) : undefined
						}
						ungrouping={ungrouping}
					/>
				) : (
					<Stack sx={{ padding: 2 }}>
						{blocks.length === 0 ? (
							<Typography
								variant='body2'
								sx={{ py: 1, px: 1.5, textAlign: 'center', color: 'text.secondary', mb: 2 }}
							>
								Подпись пуста. Добавьте первый блок.
							</Typography>
						) : (
							<Stack spacing={0.75}>{renderList(blocks, 0)}</Stack>
						)}

						<Button
							onClick={() => blockForm.open({})}
							variant='outlined'
							sx={{ borderStyle: 'dashed', mt: 1 }}
							startIcon={<PlusIcon sx={{ fontSize: 18 }} />}
						>
							Добавить блок
						</Button>
					</Stack>
				)}
			</Stack>
		</Paper>
	)
}
