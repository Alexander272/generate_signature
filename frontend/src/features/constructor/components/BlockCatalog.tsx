import { List, ListItemButton, ListItemIcon, ListItemText } from '@mui/material'

import { useAppDispatch } from '@/hooks/redux'
import { addBlock } from '../constructorSlice'
import { blockList } from '../registry/blockRegistry'

export const BlockCatalog = () => {
	const dispatch = useAppDispatch()

	return (
		<List dense>
			{blockList.map(block => (
				<ListItemButton key={block.type} onClick={() => dispatch(addBlock(block.type))} title={block.description}>
					<ListItemIcon sx={{ minWidth: 32 }}>{block.icon}</ListItemIcon>
					<ListItemText primary={block.label} primaryTypographyProps={{ fontSize: '0.9rem' }} />
				</ListItemButton>
			))}
		</List>
	)
}