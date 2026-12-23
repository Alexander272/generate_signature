import type { CSSProperties, FC, ReactNode } from 'react'
import { Box, Typography } from '@mui/material'

import { buildPreviewDocument, PREVIEW_IFRAME_SANDBOX } from './previewDocument'

type Props = {
	/** HTML подписи от бэка; пусто — показываем emptyText. */
	html: string
	/** Текст/узел пустого состояния (нет html). */
	emptyText?: ReactNode
	/** Высота iframe, px. */
	height?: number
	/**
	 * Рамка вокруг листа (constructor/generator): iframe в рамке с фоном,
	 * пустое состояние — центрированный бокс. Без рамки (диалог превью):
	 * голый iframe, пустое состояние — серая подпись.
	 */
	bordered?: boolean
	/** Ширина листа, напр. '900px' у переключателя ширины в конструкторе. */
	width?: string
	style?: CSSProperties
}

/**
 * Общий кадр превью подписи: sandboxed iframe с документом от бэка
 * (ссылки внутри отключены) или пустое состояние. Шапки/кнопок вокруг
 * нет — их рисуют вызывающие (конструктор, генератор, диалог).
 */
export const SignatureFrame: FC<Props> = ({
	html,
	emptyText,
	height = 520,
	bordered = true,
	width,
	style,
}) => (
	<Box sx={{ width: width ?? '100%', maxWidth: '100%', mx: 'auto', transition: 'width 0.2s ease' }}>
		{html ? (
			<iframe
				title='Предпросмотр подписи'
				sandbox={PREVIEW_IFRAME_SANDBOX}
				srcDoc={buildPreviewDocument(html)}
				style={
					bordered
						? {
								width: '100%',
								height,
								border: '1px solid #e1e4e8',
								borderRadius: 8,
								background: '#fff',
								display: 'block',
								...style,
							}
						: { width: '100%', height, border: 'none', ...style }
				}
			/>
		) : bordered ? (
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
					{emptyText}
				</Typography>
			</Box>
		) : (
			<Typography color='text.secondary'>{emptyText}</Typography>
		)}
	</Box>
)
