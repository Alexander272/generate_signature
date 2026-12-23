import { useRef, useState, type FC, type MouseEvent } from 'react'
import {
	Box,
	InputBase,
	IconButton,
	Menu,
	MenuItem,
	Stack,
	Tooltip,
	Typography,
	type SxProps,
	type Theme,
} from '@mui/material'
import { DatabaseIcon, XIcon } from 'lucide-mui'
import type { FieldSpec } from '@/features/templates/types/brick'

export const exactFieldKey = (value: string): string | null => {
	const match = value.match(/^\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}$/)
	return match ? match[1] : null
}

interface Props {
	value: string
	placeholder?: string
	/** Многострочный ввод (textarea): переносы строк в значении значимы. */
	multiline?: boolean
	allowFieldRef: boolean
	fields: FieldSpec[]
	onChange: (value: string) => void
	sx?: SxProps<Theme>
}

export const FieldRefTextField: FC<Props> = ({ value, placeholder, multiline, allowFieldRef, fields, onChange, sx }) => {
	const [anchor, setAnchor] = useState<HTMLElement | null>(null)
	// Реф на носитель текста: input в обычном режиме, textarea в multiline.
	const inputRef = useRef<HTMLInputElement & HTMLTextAreaElement>(null)

	const boundKey = exactFieldKey(value)
	const boundField = boundKey ? fields.find(f => f.key === boundKey) : undefined

	const openMenu = (e: MouseEvent<HTMLElement>) => setAnchor(e.currentTarget)
	const closeMenu = () => setAnchor(null)

	const pickField = (key: string) => {
		if (boundKey) {
			onChange(`{{${key}}}`)
		} else {
			const input = inputRef.current
			const start = input?.selectionStart ?? value.length
			const end = input?.selectionEnd ?? start
			onChange(`${value.slice(0, start)}{{${key}}}${value.slice(end)}`)
		}
		closeMenu()
	}

	return (
		<>
			<Box
				sx={[
					theme => ({
						display: 'flex',
						// У textarea текст начинается сверху, привязанное поле — одна строка по центру.
						alignItems: multiline && !boundKey ? 'flex-start' : 'center',
						width: '100%',
						boxSizing: 'border-box',
						// Точные размеры и отступы TextField (variant="outlined", size="small")
						minHeight: 40,
						px: '14px',
						py: '4px',
						borderRadius: `${2 * +theme.shape.borderRadius}px`,
						border: '1px solid',
						borderColor: boundKey
							? 'primary.main'
							: theme.palette.mode === 'light'
								? 'rgba(0, 0, 0, 0.23)'
								: 'rgba(255, 255, 255, 0.23)',
						bgcolor: boundKey ? 'primary.light' : 'transparent',
						transition: theme.transitions.create(['border-color', 'box-shadow'], {
							duration: theme.transitions.duration.shortest,
						}),
						// Hover как у OutlinedInput
						'&:hover': !boundKey
							? {
									borderColor: 'text.primary',
								}
							: undefined,
						// Focus как у OutlinedInput (внутренняя обводка через inset box-shadow)
						'&:focus-within': !boundKey
							? {
									borderColor: 'primary.main',
									boxShadow: `inset 0 0 0 1px ${theme.palette.primary.main}`,
								}
							: undefined,
					}),
					...(Array.isArray(sx) ? sx : [sx]),
				]}
			>
				{boundKey ? (
					<>
						<DatabaseIcon sx={{ fontSize: 16, color: 'primary.main', flexShrink: 0, mr: 0.5 }} />
						<Typography
							noWrap
							sx={{
								flexGrow: 1,
								flex: '1 1 0',
								minWidth: 0,
								overflow: 'hidden',
							}}
						>
							{boundField?.label ?? boundKey}
						</Typography>
						<Tooltip title='Сменить поле'>
							<IconButton onClick={openMenu} sx={{ flexShrink: 0 }}>
								<DatabaseIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>
						<Tooltip title='Отвязать, ввести текстом'>
							<IconButton onClick={() => onChange('')} sx={{ mr: -0.75, flexShrink: 0 }}>
								<XIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>
					</>
				) : (
					<InputBase
						fullWidth
						inputRef={inputRef}
						multiline={multiline}
						minRows={multiline ? 4 : undefined}
						placeholder={placeholder}
						value={value}
						onChange={e => onChange(e.target.value)}
						sx={{
							// Дефолтный шрифт InputBase совпадает с TextField (1rem / body1);
							// textarea в multiline — тот же носитель текста.
							'& input': {
								p: 0,
							},
							'& textarea': {
								p: 0,
								resize: 'vertical',
							},
						}}
						endAdornment={
							allowFieldRef ? (
								<Tooltip title='Вставить переменную в текст'>
									{/* Отрицательный margin компенсирует правый padding 14px, как InputAdornment в MUI */}
									<IconButton size='small' onClick={openMenu} sx={{ p: 0.5, mr: -0.75, ml: 0.5 }}>
										<DatabaseIcon sx={{ fontSize: 16 }} />
									</IconButton>
								</Tooltip>
							) : null
						}
					/>
				)}
			</Box>

			<Menu
				anchorEl={anchor}
				open={Boolean(anchor)}
				onClose={closeMenu}
				slotProps={{ paper: { sx: { maxHeight: 320 } } }}
			>
				{fields.map(field => (
					<MenuItem key={field.key} selected={field.key === boundKey} onClick={() => pickField(field.key)}>
						<Stack spacing={0}>
							<Typography variant='body2'>{field.label}</Typography>
							<Typography variant='caption' color='text.secondary'>
								{field.key}
							</Typography>
						</Stack>
					</MenuItem>
				))}
				{fields.length === 0 && <MenuItem disabled>Нет доступных полей</MenuItem>}
			</Menu>
		</>
	)
}
