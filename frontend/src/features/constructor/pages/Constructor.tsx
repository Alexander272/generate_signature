import { useEffect, useMemo, useState } from 'react'
import { Button, Paper, Stack, Typography } from '@mui/material'

import { Header } from '../components/Header'
import { Preview } from '../components/Preview/Preview'
import { UsedBlocks } from '../components/Blocks/UsedBlocks'
import { BlockDialog } from '../components/Blocks/BlockDialog'
import { insertBlock, type BlockTarget } from '../components/Blocks/blockTree'
import { TemplateFormDialog } from '@/features/templates/components/TemplateFormDialog'
import { Fallback } from '@/components/Fallback/Fallback'
import { useGetBricksQuery } from '@/features/templates/api/templateApiSlice'
import type { Template, TemplateBlock } from '@/features/templates/types/template'
import type { BrickLevel } from '@/features/templates/types/brick'

export const Constructor = () => {
	const [mode, setMode] = useState<BrickLevel>('simple')
	// Выбранный шаблон: Header его показывает/меняет, TemplateFormDialog
	// возвращает сюда созданный/обновлённый через onSuccess.
	const [template, setTemplate] = useState<Template | undefined>(undefined)
	// Черновик блоков выбранного шаблона: редактируется деревом/панелью,
	// на страницу прокидываются только операции над ним.
	const [blocks, setBlocks] = useState<TemplateBlock[]>([])
	const [selectedId, setSelectedId] = useState<string | null>(null)

	const {
		data: bricksData,
		isLoading: bricksLoading,
		isError: bricksIsError,
		refetch: refetchBricks,
	} = useGetBricksQuery()

	const bricks = useMemo(() => bricksData?.data.bricks ?? [], [bricksData])
	const bricksByName = useMemo(() => new Map(bricks.map(brick => [brick.name, brick])), [bricks])
	const fields = useMemo(() => bricksData?.data.fields ?? [], [bricksData])

	// Новый выбранный шаблон — новый черновик из его блоков. Зависимость
	// только от id: правка имени через TemplateFormDialog тот же шаблон
	// не должен сбрасывать несохранённые правки блоков.
	const templateId = template?.id
	useEffect(() => {
		setBlocks(template?.blocks ?? [])
		setSelectedId(null)
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [templateId])

	const handleAddBlock = (block: TemplateBlock, target: BlockTarget) => {
		setBlocks(current => insertBlock(current, block, target))
		setSelectedId(block.instanceId)
	}

	if (bricksLoading) return <Fallback />

	if (bricksIsError) {
		return (
			<Paper variant='outlined' sx={{ p: 3 }}>
				<Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
					<Typography color='error'>Не удалось загрузить каталог кирпичиков.</Typography>
					<Button variant='outlined' onClick={() => refetchBricks()}>
						Повторить
					</Button>
				</Stack>
			</Paper>
		)
	}

	return (
		<Stack spacing={2} sx={{ pb: 2 }}>
			<Header mode={mode} setMode={setMode} template={template} onTemplateChange={setTemplate} />

			<Stack direction={'row'} spacing={2}>
				<UsedBlocks
					blocks={blocks}
					bricksByName={bricksByName}
					fields={fields}
					mode={mode}
					selectedId={selectedId}
					onBlocksChange={setBlocks}
					onSelect={setSelectedId}
				/>
				<Preview blocks={blocks} fields={fields} defaultValues={template?.defaultValues} />
			</Stack>

			{/* Глобальные модалки страницы (features/dialog): состояние открытия — в слайсе */}
			<TemplateFormDialog onSuccess={setTemplate} />
			<BlockDialog bricks={bricks} mode={mode} onAdd={handleAddBlock} />
		</Stack>
	)
}
