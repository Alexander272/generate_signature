import { useMemo, useState, type FC } from 'react'
import { Box, Paper, Stack, Typography } from '@mui/material'
import { EyeIcon } from 'lucide-mui'

import { SegmentedToggleGroup, type SegmentedOption } from '@/components/SegmentedToggleGroup/SegmentedToggleGroup'
import { SignatureFrame } from '@/components/SignaturePreview/SignatureFrame'
import { useSignaturePreview } from '@/hooks/useSignaturePreview'
import { usePreviewBlocksMutation } from '@/features/templates/api/templateApiSlice'
import type { TemplateBlock } from '@/features/templates/types/template'

type PreviewWidth = 'full' | '900' | '600' | '360'

const WIDTH_OPTIONS: SegmentedOption<PreviewWidth>[] = [
	{ value: 'full', label: 'Вся ширина' },
	{ value: '900', label: '900 px' },
	{ value: '600', label: '600 px' },
	{ value: '360', label: '360 px' },
]

interface Props {
	blocks: TemplateBlock[]
	/** Общие значения выбранного шаблона: бэк (/preview) подмешает их
	 *  поверх своих демо-значений конструктора. */
	defaultValues?: Record<string, unknown>
}

// Живое превью черновика блоков: рендер с бэка (previewBlocks), демо-значения
// полей для отсутствующих значений подставляет бэк (SampleValuesFor) —
// фронтовых образцов здесь нет. Дебаунс правок — useSignaturePreview.
// Ширина листа — переключатель сверху справа: вся доступная по умолчанию,
// фиксы 900/600/360 для проверки вёрстки подписи.
export const Preview: FC<Props> = ({ blocks, defaultValues }) => {
	const [width, setWidth] = useState<PreviewWidth>('full')

	const [previewBlocks] = usePreviewBlocksMutation()

	const previewInput = useMemo(
		() => (blocks.length > 0 ? { blocks, defaultValues } : null),
		[blocks, defaultValues],
	)
	const { html, error, loading } = useSignaturePreview(previewInput, input =>
		previewBlocks({ blocks: input.blocks, defaultValues: input.defaultValues }).unwrap(),
	)

	const sheetWidth = width === 'full' ? '100%' : `${width}px`

	return (
		<Paper
			variant='outlined'
			sx={{
				p: 1.5,
				flexGrow: 1,
				minWidth: 0,
				position: 'sticky',
				top: 16,
				alignSelf: 'flex-start',
			}}
		>
			<Stack spacing={1}>
				<Stack direction='row' spacing={3} sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
					<Stack direction={'row'} spacing={1} sx={{ alignItems: 'center' }}>
						<EyeIcon sx={{ fontSize: 18, color: 'primary.main', mr: 1 }} />
						<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
							Предпросмотр
						</Typography>
					</Stack>

					<SegmentedToggleGroup
						value={width}
						onChange={setWidth}
						options={WIDTH_OPTIONS}
						ariaLabel='Ширина предпросмотра'
					/>

					{loading && (
						<Typography variant='caption' color='text.secondary'>
							обновляется…
						</Typography>
					)}
				</Stack>

				{error && (
					<Typography variant='body2' color='error'>
						{error}
					</Typography>
				)}

				<Box sx={{ bgcolor: 'background.default', borderRadius: 2, p: 2 }}>
					<SignatureFrame
						html={html}
						width={sheetWidth}
						emptyText={
							error
								? 'Предпросмотр недоступен при текущих параметрах блоков.'
								: 'Добавьте блок — здесь появится живое превью с демо-данными.'
						}
					/>
				</Box>
			</Stack>
		</Paper>
	)
}
