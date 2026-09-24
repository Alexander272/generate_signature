import { Box, IconButton, Paper, Stack, Tooltip, Typography } from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import KeyboardArrowUpIcon from '@mui/icons-material/KeyboardArrowUp'
import KeyboardArrowDownIcon from '@mui/icons-material/KeyboardArrowDown'

import { useAppDispatch, useAppSelector } from '@/hooks/redux'
import { getBlocks, getSelectedBlockId, moveBlock, removeBlock, selectBlock } from '../constructorSlice'
import { blockRegistry } from '../registry/blockRegistry'

export const BlocksCanvas = () => {
	const dispatch = useAppDispatch()
	const blocks = useAppSelector(getBlocks)
	const selectedId = useAppSelector(getSelectedBlockId)

	return (
		<Box pb={2}>
			{blocks.length === 0 && (
				<Box p={4} textAlign={'center'} color='text.disabled'>
					Добавьте блоки из каталога слева
				</Box>
			)}
			{blocks.map((block, index) => {
				const definition = blockRegistry[block.type]
				const isSelected = selectedId === block.id
				return (
					<Paper
						key={block.id}
						variant='outlined'
						sx={{
							p: 1.5,
							mb: 1,
							cursor: 'pointer',
							borderColor: isSelected ? 'primary.main' : undefined,
							borderLeft: isSelected ? '4px solid primary.main' : undefined,
							bgcolor: isSelected ? 'action.selected' : undefined,
						}}
						onClick={() => dispatch(selectBlock(block.id))}
					>
						<Stack direction={'row'} alignItems={'center'} spacing={1}>
							<Typography variant='body2' flexGrow={1}>
								{definition?.icon} {definition?.label}
							</Typography>
							<Tooltip title='Вверх'>
								<span>
									<IconButton
										size='small'
										disabled={index === 0}
										onClick={e => {
											e.stopPropagation()
											dispatch(moveBlock({ id: block.id, direction: 'up' }))
										}}
									>
										<KeyboardArrowUpIcon fontSize='small' />
									</IconButton>
								</span>
							</Tooltip>
							<Tooltip title='Вниз'>
								<span>
									<IconButton
										size='small'
										disabled={index === blocks.length - 1}
										onClick={e => {
											e.stopPropagation()
											dispatch(moveBlock({ id: block.id, direction: 'down' }))
										}}
									>
										<KeyboardArrowDownIcon fontSize='small' />
									</IconButton>
								</span>
							</Tooltip>
							<Tooltip title='Удалить'>
								<IconButton
									size='small'
									color='error'
									onClick={e => {
										e.stopPropagation()
										dispatch(removeBlock(block.id))
									}}
								>
									<DeleteIcon fontSize='small' />
								</IconButton>
							</Tooltip>
						</Stack>
					</Paper>
				)
			})}
		</Box>
	)
}