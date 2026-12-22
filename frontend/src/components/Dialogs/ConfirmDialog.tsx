import { type FC } from 'react'
import { Button, Typography } from '@mui/material'

import { Dialog } from './Dialog'

type Props = {
	open: boolean
	title: string
	message: string
	confirmLabel?: string
	confirmColor?: 'primary' | 'error' | 'warning'
	onConfirm: () => void
	onCancel: () => void
	loading?: boolean
	loadingLabel?: string
}

// Локальный диалог подтверждения на общем шелле Dialog.
// В глобальный реестр (features/dialog) НЕ выносится: колбэки onConfirm
// несериализуемы и в Redux-контекст не кладутся — подтверждения со своей
// логикой делаются отдельными вариант-диалогами в фичах.
export const ConfirmDialog: FC<Props> = ({
	open,
	title,
	message,
	confirmLabel = 'Подтвердить',
	confirmColor = 'primary',
	onConfirm,
	onCancel,
	loading = false,
	loadingLabel = 'Удаление...',
}) => {
	return (
		<Dialog
			open={open}
			onClose={onCancel}
			title={title}
			maxWidth='xs'
			body={<Typography color='text.secondary'>{message}</Typography>}
			actions={
				<>
					<Button onClick={onCancel} variant='outlined' disabled={loading}>
						Отмена
					</Button>
					<Button onClick={onConfirm} variant='contained' color={confirmColor} disabled={loading}>
						{loading ? loadingLabel : confirmLabel}
					</Button>
				</>
			}
		/>
	)
}
