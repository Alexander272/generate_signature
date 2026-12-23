import { useState } from 'react'
import { Box, Button, IconButton, Menu, MenuItem, Stack, Tooltip, Typography } from '@mui/material'
import type { TemplateBlock } from '@/features/templates/types/template'
import type { BrickSpec } from '@/features/templates/types/brick'
import { ArrowLeftIcon, EllipsisIcon, EyeIcon, EyeOffIcon } from 'lucide-mui'

export const titleOf = (block: TemplateBlock, byName: Map<string, BrickSpec>) =>
	byName.get(block.brick)?.title ?? block.brick

type HeaderProps = {
	block: TemplateBlock
	/** Цепочка предков включая сам блок последним (breadcrumbs). */
	path: TemplateBlock[]
	bricksByName: Map<string, BrickSpec>
	onChange: (block: TemplateBlock) => void
	onBack: () => void
	onSelect: (instanceId: string) => void
}

export function BlockEditorHeader({ block, path, bricksByName, onChange, onBack, onSelect }: HeaderProps) {
	const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null)

	const ancestors = path.slice(0, -1)
	const hasCollapsed = ancestors.length > 2

	const firstAncestor = ancestors[0]
	const middleAncestors = hasCollapsed ? ancestors.slice(1, -1) : []
	const lastAncestor = ancestors.length > 1 ? ancestors[ancestors.length - 1] : null

	const crumbButtonSx = {
		minWidth: 0,
		px: 0.75,
		py: 0.25,
		fontSize: 12,
		fontWeight: 500,
		textTransform: 'none',
		maxWidth: 140,
		display: 'block',
		overflow: 'hidden',
		textOverflow: 'ellipsis',
		whiteSpace: 'nowrap',
	}

	return (
		<Box
			sx={{
				position: 'sticky',
				top: 0,
				zIndex: 10,
				bgcolor: 'grey.50',
				borderBottom: '1px solid',
				borderColor: 'divider',
				px: 2,
				py: 1.5,
			}}
		>
			{/* Строка 1: Вся ширина отдана под навигацию */}
			<Stack direction='row' spacing={0.25} sx={{ alignItems: 'center', minWidth: 0, mb: 0.75 }}>
				<Button
					size='small'
					onClick={onBack}
					sx={{ ...crumbButtonSx, flexShrink: 0, pl: 0, display: 'flex', alignItems: 'center', height: 25 }}
				>
					<ArrowLeftIcon sx={{ fontSize: 14, mr: 0.5 }} />
					<Typography sx={{ fontSize: 'inherit', lineHeight: 1 }}>Состав</Typography>
				</Button>

				{firstAncestor && (
					<>
						<Typography variant='caption' color='text.disabled'>
							/
						</Typography>
						<Button
							size='small'
							onClick={() => onSelect(firstAncestor.instanceId)}
							title={titleOf(firstAncestor, bricksByName)}
							sx={crumbButtonSx}
						>
							{titleOf(firstAncestor, bricksByName)}
						</Button>
					</>
				)}

				{hasCollapsed && (
					<>
						<Typography variant='caption' color='text.disabled'>
							/
						</Typography>
						<IconButton
							size='small'
							onClick={e => setAnchorEl(e.currentTarget)}
							title='Показать промежуточные уровни'
							sx={{ p: 0.25, borderRadius: 1, bgcolor: 'action.hover' }}
						>
							<EllipsisIcon sx={{ fontSize: 16 }} />
						</IconButton>

						<Menu
							anchorEl={anchorEl}
							open={Boolean(anchorEl)}
							onClose={() => setAnchorEl(null)}
							slotProps={{ paper: { sx: { mt: 0.5, minWidth: 160 } } }}
						>
							{middleAncestors.map((item, idx) => (
								<MenuItem
									key={item.instanceId}
									dense
									onClick={() => {
										onSelect(item.instanceId)
										setAnchorEl(null)
									}}
									sx={{ fontSize: 13, pl: 1.5 + idx * 1.2 }}
								>
									↳ {titleOf(item, bricksByName)}
								</MenuItem>
							))}
						</Menu>
					</>
				)}

				{lastAncestor && (
					<>
						<Typography variant='caption' color='text.disabled'>
							/
						</Typography>
						<Button
							size='small'
							onClick={() => onSelect(lastAncestor.instanceId)}
							title={titleOf(lastAncestor, bricksByName)}
							sx={crumbButtonSx}
						>
							{titleOf(lastAncestor, bricksByName)}
						</Button>
					</>
				)}
			</Stack>

			{/* Строка 2: Название элемента + Иконки действий справа */}
			<Stack direction='row' spacing={1} sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
				<Typography
					variant='subtitle1'
					sx={{
						fontWeight: 600,
						lineHeight: 1.25,
						color: block.enabled ? 'text.primary' : 'text.disabled',
						transition: 'color 0.15s',
					}}
				>
					{titleOf(block, bricksByName)}
				</Typography>

				<Stack direction='row' spacing={0.25} sx={{ alignItems: 'center', flexShrink: 0 }}>
					<Tooltip title={block.enabled ? 'Скрыть из подписи' : 'Показывать в подписи'}>
						<IconButton
							size='small'
							onClick={() => onChange({ ...block, enabled: !block.enabled })}
							sx={{
								color: block.enabled ? 'text.secondary' : 'text.disabled',
								bgcolor: block.enabled ? 'transparent' : 'action.hover',
							}}
						>
							{block.enabled ? <EyeIcon sx={{ fontSize: 18 }} /> : <EyeOffIcon sx={{ fontSize: 18 }} />}
						</IconButton>
					</Tooltip>
				</Stack>
			</Stack>
		</Box>
	)
}
