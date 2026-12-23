import { useMemo, useState, type FC } from 'react'
import { IconButton, Paper, Stack, Typography } from '@mui/material'
import { ChevronLeftIcon, ChevronRightIcon, EyeIcon } from 'lucide-mui'

import { SignatureFrame } from '@/components/SignaturePreview/SignatureFrame'
import { useSignaturePreview } from '@/hooks/useSignaturePreview'
import { useRenderTemplateMutation } from '@/features/templates/api/templateApiSlice'

type Props = {
	/** Шаблон превью; нет — превью пусто. */
	templateId?: string
	/** Очищенные значения активной строки грида. */
	values: Record<string, unknown>
	/** Индекс активной строки грида (подпись «строка N»). */
	rowIndex: number
	rowCount: number
}

/**
 * Превью по активной строке грида: рендер с бэка и дебаунс инпута живут в
 * useSignaturePreview, страница передаёт только текущие значения.
 *
 * Сворачивается по горизонтали: по умолчанию — узкая вертикальная полоса
 * справа (48px), чтобы не отнимать ширину у таблицы; разворачивается
 * стрелкой в прежний блок. Рендер при сворачивании не останавливается.
 */
export const Preview: FC<Props> = ({ templateId, values, rowIndex, rowCount }) => {
	const [expanded, setExpanded] = useState(false)

	const [renderTemplate] = useRenderTemplateMutation()

	const input = useMemo(
		() => (templateId ? { id: templateId, values } : null),
		[templateId, values],
	)
	const { html, error, loading } = useSignaturePreview(input, current =>
		renderTemplate({ id: current.id, values: current.values }).unwrap(),
	)

	return (
		<Paper
			variant='outlined'
			// Свёрнутая полоса целиком — кнопка «развернуть»: кнопку не нужно
			// искать взглядом. В развёрнутом виде клик по содержимому (превью)
			// ничего не делает — сворачивает только стрелка.
			onClick={!expanded ? () => setExpanded(true) : undefined}
			title={!expanded ? 'Развернуть предпросмотр' : undefined}
			sx={{
				p: expanded ? 1.5 : 1,
				flex: expanded ? '1 1 380px' : '0 0 48px',
				minWidth: expanded ? 300 : 48,
				position: 'sticky',
				top: 16,
				cursor: expanded ? 'default' : 'pointer',
				transition: 'flex-basis 0.3s ease, min-width 0.3s ease, padding 0.3s ease',
			}}
		>
			<Stack spacing={1} sx={{ alignItems: expanded ? 'stretch' : 'center' }}>
				<Stack
					direction={expanded ? 'row' : 'column'}
					spacing={1}
					sx={{ alignItems: 'center' }}
				>
					<EyeIcon sx={{ fontSize: 18, color: 'primary.main' }} />
					{expanded ? (
						<>
							<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
								Предпросмотр
							</Typography>
							<Typography variant='caption' color='text.secondary'>
								строка {Math.min(rowIndex + 1, Math.max(rowCount, 1))}
							</Typography>
							{loading && (
								<Typography variant='caption' color='text.secondary'>
									обновляется…
								</Typography>
							)}
							<Stack sx={{ flexGrow: 1 }} />
						</>
					) : (
						<Typography
							variant='subtitle2'
							sx={{ fontWeight: 600, writingMode: 'vertical-rl', letterSpacing: 1 }}
						>
							Предпросмотр
						</Typography>
					)}
					<IconButton
						size='small'
						onClick={event => {
							// Не даём клику всплыть до Paper: в свёрнутом виде он и так
							// разворачивает, а кнопка должна переключать однозначно.
							event.stopPropagation()
							setExpanded(prev => !prev)
						}}
						aria-label={expanded ? 'Свернуть предпросмотр' : 'Развернуть предпросмотр'}
						title={expanded ? 'Свернуть предпросмотр' : 'Развернуть предпросмотр'}
					>
						{expanded ? <ChevronRightIcon sx={{ fontSize: 20 }} /> : <ChevronLeftIcon sx={{ fontSize: 20 }} />}
					</IconButton>
				</Stack>

				{expanded &&
					(error ? (
						<Typography variant='body2' color='error'>
							{error}
						</Typography>
					) : (
						<SignatureFrame
							html={html}
							emptyText='Предпросмотр появится после загрузки полей шаблона.'
						/>
					))}
			</Stack>
		</Paper>
	)
}
