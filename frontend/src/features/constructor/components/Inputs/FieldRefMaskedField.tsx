import { useState, type FC, type MouseEvent } from 'react'
import { Box, IconButton, Menu, MenuItem, Stack, Tooltip, Typography, type SxProps, type Theme } from '@mui/material'
import { DatabaseIcon, XIcon } from 'lucide-mui'

import type { FieldSpec } from '@/features/templates/types/brick'
import { exactFieldKey } from './FieldRefTextField'
import { MaskedInput } from './MaskedInput'

interface Props {
	value: string
	mask: string
	placeholder?: string
	ariaLabel?: string
	allowFieldRef: boolean
	fields: FieldSpec[]
	onChange: (value: string) => void
	sx?: SxProps<Theme>
}

export const FieldRefMaskedField: FC<Props> = ({
	value,
	mask,
	placeholder,
	ariaLabel,
	allowFieldRef,
	fields,
	onChange,
	sx,
}) => {
	const [anchor, setAnchor] = useState<HTMLElement | null>(null)

	const boundKey = exactFieldKey(value)
	const boundField = boundKey ? fields.find(f => f.key === boundKey) : undefined
	const boundLabel = boundField?.label ?? boundKey ?? ''

	const openMenu = (e: MouseEvent<HTMLElement>) => setAnchor(e.currentTarget)
	const closeMenu = () => setAnchor(null)

	// В поле с маской нельзя смешивать текст и {{key}}, поэтому выбор из меню
	// всегда целиком привязывает поле как бейдж.
	const pickField = (key: string) => {
		onChange(`{{${key}}}`)
		closeMenu()
	}

	return (
		<>
			<Box
				sx={[
					theme => ({
						display: 'flex',
						alignItems: 'center',
						gap: 1,
						width: '100%',
						minWidth: 0,
						overflow: 'hidden',
						boxSizing: 'border-box',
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
						'&:hover': !boundKey
							? {
									borderColor: 'text.primary',
								}
							: undefined,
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
						<DatabaseIcon sx={{ fontSize: 16, color: 'primary.main', flexShrink: 0 }} />
						<Tooltip title={boundLabel} enterDelay={400}>
							<Typography
								noWrap
								sx={{
									flexGrow: 1,
									flex: '1 1 0',
									minWidth: 0,
									overflow: 'hidden',
								}}
							>
								{boundLabel}
							</Typography>
						</Tooltip>
						<Tooltip title='Сменить поле'>
							<IconButton size='small' onClick={openMenu} sx={{ p: 0.5, flexShrink: 0 }}>
								<DatabaseIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>
						<Tooltip title='Отвязать, ввести по маске'>
							<IconButton
								size='small'
								onClick={() => onChange('')}
								sx={{ p: 0.5, mr: -0.75, flexShrink: 0 }}
							>
								<XIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>
					</>
				) : (
					<>
						<MaskedInput
							value={value}
							mask={mask}
							placeholder={placeholder}
							ariaLabel={ariaLabel}
							onChange={onChange}
							style={{
								flex: '1 1 0',
								minWidth: 0,
								textOverflow: 'ellipsis',
							}}
						/>
						{allowFieldRef && (
							<Tooltip title='Выбрать поле из источника'>
								<IconButton
									size='small'
									onClick={openMenu}
									sx={{ p: 0.5, mr: -0.75, ml: 0.5, flexShrink: 0 }}
								>
									<DatabaseIcon sx={{ fontSize: 16 }} />
								</IconButton>
							</Tooltip>
						)}
					</>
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
