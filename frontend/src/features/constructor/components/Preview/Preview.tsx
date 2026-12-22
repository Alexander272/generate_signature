import { useEffect, useMemo, useState, type FC } from 'react'
import { Box, Paper, Stack, Typography } from '@mui/material'
import { EyeIcon } from 'lucide-mui'

import { SegmentedToggleGroup, type SegmentedOption } from '@/components/SegmentedToggleGroup/SegmentedToggleGroup'
import type { IFetchError } from '@/app/types/error'
import { usePreviewBlocksMutation } from '@/features/templates/api/templateApiSlice'
import { buildPreviewDocument, PREVIEW_IFRAME_SANDBOX } from '@/features/templates/utils/previewDocument'
import type { FieldSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { applyDefaultValues, sampleValuesFor } from '../../utils/blocks'

type PreviewWidth = 'full' | '900' | '600' | '360'

const WIDTH_OPTIONS: SegmentedOption<PreviewWidth>[] = [
	{ value: 'full', label: 'Вся ширина' },
	{ value: '900', label: '900 px' },
	{ value: '600', label: '600 px' },
	{ value: '360', label: '360 px' },
]

interface Props {
	blocks: TemplateBlock[]
	fields: FieldSpec[]
	/** Общие значения выбранного шаблона: превью показывает их, а не демо-образцы. */
	defaultValues?: Record<string, unknown>
}

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

// Живое превью черновика блоков: рендер с бэка (previewBlocks) по демо-значениям
// полей, с дебаунсом правок. Ширина листа — переключатель сверху справа:
// вся доступная по умолчанию, фиксы 900/600/360 для проверки вёрстки подписи.
export const Preview: FC<Props> = ({ blocks, fields, defaultValues }) => {
	const [width, setWidth] = useState<PreviewWidth>('full')
	const [html, setHtml] = useState('')
	const [error, setError] = useState<string | null>(null)
	const [loading, setLoading] = useState(false)

	const [previewBlocks] = usePreviewBlocksMutation()
	const sampleValues = useMemo(
		() => applyDefaultValues(sampleValuesFor(fields), defaultValues),
		[fields, defaultValues],
	)

	useEffect(() => {
		if (blocks.length === 0) {
			setHtml('')
			setError(null)
			setLoading(false)
			return
		}
		let cancelled = false
		setLoading(true)
		const timer = setTimeout(async () => {
			try {
				const next = await previewBlocks({ blocks, values: sampleValues }).unwrap()
				if (!cancelled) {
					setHtml(next)
					setError(null)
				}
			} catch (err) {
				if (!cancelled) setError(errorMessage(err, 'Не удалось сформировать предпросмотр'))
			} finally {
				if (!cancelled) setLoading(false)
			}
		}, 400)
		return () => {
			cancelled = true
			clearTimeout(timer)
		}
	}, [blocks, sampleValues, previewBlocks])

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
					<Box sx={{ width: sheetWidth, maxWidth: '100%', mx: 'auto', transition: 'width 0.2s ease' }}>
						{html ? (
							<iframe
								title='Предпросмотр подписи'
								sandbox={PREVIEW_IFRAME_SANDBOX}
								srcDoc={buildPreviewDocument(html)}
								style={{
									width: '100%',
									height: 520,
									border: '1px solid #e1e4e8',
									borderRadius: 8,
									background: '#fff',
									display: 'block',
								}}
							/>
						) : (
							<Box
								sx={{
									height: 240,
									display: 'flex',
									alignItems: 'center',
									justifyContent: 'center',
									bgcolor: 'background.paper',
									border: '1px solid',
									borderColor: 'divider',
									borderRadius: 2,
									px: 2,
								}}
							>
								<Typography variant='body2' color='text.secondary' sx={{ textAlign: 'center' }}>
									{error
										? 'Предпросмотр недоступен при текущих параметрах блоков.'
										: 'Добавьте блок — здесь появится живое превью с демо-данными.'}
								</Typography>
							</Box>
						)}
					</Box>
				</Box>
			</Stack>
		</Paper>
	)
}
