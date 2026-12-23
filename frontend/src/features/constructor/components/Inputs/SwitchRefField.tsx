import { useState, type FC, type MouseEvent } from 'react'
import { Box, IconButton, Menu, MenuItem, Stack, Tooltip, Typography } from '@mui/material'
import { DatabaseIcon, InfoIcon, XIcon } from 'lucide-mui'

import type { FieldSpec, ParamSpec } from '@/features/templates/types/brick'
import { exactFieldKey } from './FieldRefTextField'
import { Switch } from '@/components/Switch/Switch'

interface ParamFieldProps {
	spec: ParamSpec
	value: unknown
	fields: FieldSpec[]
	onChange: (value: unknown) => void
}

export const SwitchRefField: FC<ParamFieldProps> = ({ spec, value, fields, onChange }) => {
	const [anchor, setAnchor] = useState<HTMLElement | null>(null)

	const boundKey = typeof value === 'string' ? exactFieldKey(value) : null
	const boundField = boundKey ? fields.find(f => f.key === boundKey) : undefined
	const boundLabel = boundField?.label ?? boundKey ?? ''
	const boolFields = fields.filter(f => f.type === 'bool')

	const openMenu = (e: MouseEvent<HTMLElement>) => {
		e.stopPropagation()
		setAnchor(e.currentTarget)
	}
	const closeMenu = () => setAnchor(null)
	const pickField = (key: string) => {
		onChange(`{{${key}}}`)
		closeMenu()
	}

	return (
		<>
			<Box
				onClick={() => {
					if (!boundKey) onChange(value !== true)
				}}
				sx={theme => ({
					display: 'flex',
					alignItems: 'center',
					justifyContent: 'space-between',
					gap: 0.75,
					height: 40,
					minWidth: 0,
					px: 1.25,
					borderRadius: `${2 * +theme.shape.borderRadius}px`,
					bgcolor: boundKey ? 'primary.light' : 'transparent',
					cursor: boundKey ? 'default' : 'pointer',
					userSelect: 'none',
					transition: theme.transitions.create(['background-color'], {
						duration: theme.transitions.duration.shortest,
					}),
					'&:hover': !boundKey
						? {
								bgcolor: 'action.hover',
							}
						: undefined,
				})}
			>
				{/* Левая часть: свитч + подпись (или только имя привязанного поля) */}
				<Stack direction='row' spacing={0.75} sx={{ alignItems: 'center', minWidth: 0, flex: '1 1 0' }}>
					<Switch
						checked={boundKey !== null || value === true}
						disabled={boundKey !== null}
						onChange={e => onChange(e.target.checked)}
						onClick={e => e.stopPropagation()}
						slotProps={{ input: { 'aria-label': spec.label } }}
						sx={{
							ml: -0.75,
							flexShrink: 0,
						}}
					/>

					{boundKey ? (
						<Tooltip title={`${spec.label} → поле «${boundLabel}»`} enterDelay={400}>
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
					) : (
						<Typography variant='body2' noWrap sx={{ fontWeight: value === true ? 500 : 400, minWidth: 0 }}>
							{spec.label}
						</Typography>
					)}

					{spec.help && !boundKey && (
						<Tooltip title={spec.help}>
							<InfoIcon sx={{ fontSize: 14, color: 'text.secondary', flexShrink: 0 }} />
						</Tooltip>
					)}
				</Stack>

				{/* Правая часть: иконки действий */}
				{spec.allowFieldRef && (
					<Stack direction='row' sx={{ alignItems: 'center', flexShrink: 0, mr: -0.5 }}>
						<Tooltip title='Сменить поле'>
							<IconButton onClick={openMenu} sx={{ flexShrink: 0 }}>
								<DatabaseIcon sx={{ fontSize: 16 }} />
							</IconButton>
						</Tooltip>

						{boundKey && (
							<Tooltip title='Отвязать'>
								<IconButton onClick={() => onChange('')} sx={{ mr: -0.75, flexShrink: 0 }}>
									<XIcon sx={{ fontSize: 16 }} />
								</IconButton>
							</Tooltip>
						)}
					</Stack>
				)}
			</Box>

			<Menu
				anchorEl={anchor}
				open={Boolean(anchor)}
				onClose={closeMenu}
				slotProps={{ paper: { sx: { maxHeight: 320 } } }}
			>
				{boolFields.map(field => (
					<MenuItem key={field.key} selected={field.key === boundKey} onClick={() => pickField(field.key)}>
						<Stack spacing={0}>
							<Typography variant='body2'>{field.label}</Typography>
							<Typography variant='caption' color='text.secondary'>
								{field.key}
							</Typography>
						</Stack>
					</MenuItem>
				))}
				{boolFields.length === 0 && <MenuItem disabled>Нет bool-полей</MenuItem>}
			</Menu>
		</>
	)
}
