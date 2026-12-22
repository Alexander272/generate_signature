import { useMemo, useState, type ChangeEvent, type FC, type MouseEvent } from 'react'
import {
	Divider,
	InputAdornment,
	ListItemButton,
	ListItemIcon,
	ListItemText,
	Popover,
	Stack,
	TextField,
	Typography,
} from '@mui/material'
import { ChevronDownIcon, CopyIcon, PlusIcon, SearchIcon } from 'lucide-mui'

import type { Template } from '../types/template'
import { useDebounce } from '@/hooks/useDebounce'

type Props = {
	options: Template[]
	value: Template
	onChange: (value: Template) => void
	onNew?: () => void
	onDuplicate?: (value: Template) => void
}

export const TemplateSelect: FC<Props> = ({ options, value, onChange, onNew, onDuplicate }) => {
	const [anchorEl, setAnchorEl] = useState<HTMLDivElement | null>(null)
	const [search, setSearch] = useState('')
	// const [filtred, setFiltred] = useState(options)

	const debounced = useDebounce(search, 300)

	const handleClick = (event: MouseEvent<HTMLDivElement>) => {
		setAnchorEl(event.currentTarget)
	}
	const handleClose = () => {
		setAnchorEl(null)
	}

	const searchHandler = (e: ChangeEvent<HTMLInputElement>) => setSearch(e.target.value)

	const filtered = useMemo(() => {
		const q = debounced.trim().toLowerCase()
		if (!q) return options
		return options.filter(m => m.name.toLowerCase().includes(q))
	}, [options, debounced])

	const selectHandler = (value: Template) => () => {
		onChange(value)
		handleClose()
	}

	return (
		<Stack>
			<Stack
				direction={'row'}
				onClick={handleClick}
				sx={{
					alignItems: 'center',
					cursor: 'pointer',
					borderRadius: 2,
					px: 1.5,
					py: 0.5,
					transition: 'all 0.3s ease-in-out',
					'&:hover': { backgroundColor: '#e4f2fe' },
				}}
			>
				<Typography sx={{ fontSize: 18 }}>{value.name}</Typography>
				<ChevronDownIcon sx={{ fontSize: 16, ml: 0.5 }} />
			</Stack>

			<Popover
				open={Boolean(anchorEl)}
				anchorEl={anchorEl}
				onClose={handleClose}
				anchorOrigin={{
					vertical: 'bottom',
					horizontal: 'left',
				}}
				transformOrigin={{
					vertical: 'top',
					horizontal: 'left',
				}}
			>
				<Stack sx={{ py: 1, px: 1, width: 300 }}>
					<TextField
						value={search}
						onChange={searchHandler}
						autoFocus
						fullWidth
						placeholder='Поиск'
						sx={{ mb: 1 }}
						slotProps={{
							input: {
								startAdornment: (
									<InputAdornment position='start'>
										<SearchIcon sx={{ fontSize: 16, ml: 1 }} />
									</InputAdornment>
								),
							},
						}}
					/>
					<Divider sx={{ mb: 1 }} />

					{filtered.length === 0 ? (
						<Typography
							variant='body2'
							sx={{ py: 1, px: 1.5, textAlign: 'center', color: 'text.secondary' }}
						>
							Ничего не найдено
						</Typography>
					) : null}

					{filtered.map(f => (
						<ListItemButton
							key={f.id}
							onClick={selectHandler(f)}
							selected={f.id == value.id}
							sx={{
								borderRadius: 2,
								py: 1,
								'&.Mui-selected': {
									backgroundColor: '#e4f2fe',
									fontWeight: 600,
								},
							}}
						>
							<ListItemText
								primary={f.name}
								sx={{ m: 0, '.MuiTypography-root': { fontWeight: 'inherit' } }}
							/>

							<Typography
								variant='caption'
								sx={{ color: f.isActive ? '#027a48' : '#667085', lineHeight: 1, fontWeight: 'inherit' }}
							>
								{f.isActive ? 'Активен' : 'Выкл'}
							</Typography>
						</ListItemButton>
					))}
					{onNew || onDuplicate ? <Divider sx={{ my: 1 }} /> : null}

					{onNew && (
						<ListItemButton
							sx={{ borderRadius: 2, py: 1 }}
							onClick={() => {
								handleClose()
								onNew()
							}}
						>
							<ListItemIcon>
								<PlusIcon sx={{ fontSize: 16 }} />
							</ListItemIcon>
							<ListItemText primary='Новый шаблон' sx={{ m: 0 }} />
						</ListItemButton>
					)}
					{onDuplicate && (
						<ListItemButton
							sx={{ borderRadius: 2, py: 1 }}
							onClick={() => {
								handleClose()
								onDuplicate(value)
							}}
						>
							<ListItemIcon>
								<CopyIcon sx={{ fontSize: 16 }} />
							</ListItemIcon>
							<ListItemText primary='Дублировать' sx={{ m: 0 }} />
						</ListItemButton>
					)}
				</Stack>
			</Popover>
		</Stack>
	)
}
