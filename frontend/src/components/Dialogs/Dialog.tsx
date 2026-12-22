import type { ReactNode } from 'react'
import type { DialogProps as MuiDialogProps } from '@mui/material/Dialog'
import { IconButton, Stack, Typography, useMediaQuery, useTheme } from '@mui/material'
import MuiDialog from '@mui/material/Dialog'
import MuiDialogActions from '@mui/material/DialogActions'
import MuiDialogContent from '@mui/material/DialogContent'
import MuiDialogContentText from '@mui/material/DialogContentText'
import MuiDialogTitle from '@mui/material/DialogTitle'
import { XIcon } from 'lucide-mui'

interface IDialogProps extends MuiDialogProps {
	title: string
	caption?: string
	headerActions?: ReactNode
	body: string | ReactNode
	actions?: ReactNode
	onClose: () => void
}

export const Dialog = (props: IDialogProps) => {
	const theme = useTheme()
	const isMobile = useMediaQuery(theme.breakpoints.down('sm'))

	const { actions, title, caption, body, headerActions, onClose, ...other } = props

	return (
		<MuiDialog
			fullWidth
			fullScreen={isMobile}
			maxWidth='md'
			slotProps={{
				paper: {
					sx: {
						borderRadius: { xs: 0, sm: '16px' },
						maxHeight: { xs: 'none', sm: '90vh' },
					},
				},
			}}
			{...other}
		>
			<MuiDialogTitle
				component='div'
				sx={{
					m: 0,
					px: { xs: 1.5, sm: 2 },
					py: 2,
					display: 'flex',
					justifyContent: 'space-between',
					alignItems: 'flex-start',
				}}
			>
				<Stack>
					<Typography variant='h6' sx={{ fontWeight: 'bold' }}>
						{title}
					</Typography>
					{caption && (
						<Typography variant='caption' component='p' sx={{ color: 'text.secondary' }}>
							{caption}
						</Typography>
					)}
				</Stack>

				{headerActions}
				<IconButton onClick={onClose} sx={{ color: 'text.secondary' }}>
					<XIcon sx={{ fontSize: 18 }} />
				</IconButton>
			</MuiDialogTitle>

			<MuiDialogContent dividers sx={{ px: { xs: 1.5, sm: 3 }, py: { xs: 2, sm: 3 } }}>
				{typeof body === 'string' ? <MuiDialogContentText>{body}</MuiDialogContentText> : body}
			</MuiDialogContent>

			{actions && (
				<MuiDialogActions
					sx={{
						justifyContent: 'space-between',
						bgcolor: 'grey.50',
						px: { xs: 1.5, sm: 2 },
						py: 2,
					}}
				>
					{actions}
				</MuiDialogActions>
			)}
		</MuiDialog>
	)
}
