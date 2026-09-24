import {
	Box,
	Button,
	Card,
	CardActionArea,
	CardContent,
	CardHeader,
	Grid,
	IconButton,
	Paper,
	Stack,
	Typography,
} from '@mui/material'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import AddIcon from '@mui/icons-material/Add'
import { useNavigate } from 'react-router'

import { useAppDispatch } from '@/hooks/redux'
import {
	useDeleteTemplateMutation,
	useGetTemplatesQuery,
} from '@/features/constructor/api/templateApiSlice'
import { resetConstructor } from '@/features/constructor/constructorSlice'
import { AppRoutes } from '@/pages/router/routes'

export const DashboardPage = () => {
	const navigate = useNavigate()
	const dispatch = useAppDispatch()
	const { data } = useGetTemplatesQuery()
	const [deleteTemplate] = useDeleteTemplateMutation()

	const templates = data?.data ?? []

	const openEditor = (id: number) => {
		dispatch(resetConstructor())
		navigate(`${AppRoutes.Constructor}?id=${id}`)
	}

	const onDelete = (id: number) => {
		void deleteTemplate(id)
	}

	return (
		<Box p={3} bgcolor='#F8F9FA' minHeight='100%'>
			<Paper sx={{ p: 3, borderRadius: 2, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
				<Stack direction={'row'} justifyContent={'space-between'} alignItems={'center'} mb={3}>
					<Typography variant='h5' fontWeight={700}>
						Дашборд
					</Typography>
					<Button
						variant='contained'
						startIcon={<AddIcon />}
						onClick={() => {
							dispatch(resetConstructor())
							navigate(AppRoutes.Constructor)
						}}
					>
						Новый шаблон
					</Button>
				</Stack>

				{templates.length === 0 && (
					<Typography color='text.secondary'>
						Шаблонов пока нет. Создайте первый — это займёт пару минут.
					</Typography>
				)}

				<Grid container spacing={2}>
					{templates.map(t => (
						<Grid component='div' size={{ xs: 12, sm: 6, md: 4 }} key={t.id}>
							<Card variant='outlined' sx={{ borderRadius: 2, height: '100%' }}>
								<CardActionArea onClick={() => openEditor(t.id)}>
									<CardHeader
										title={t.name}
										subheader={t.description}
										slotProps={{
											title: { fontWeight: 600, fontSize: '1rem' },
											subheader: { fontSize: '0.85rem' },
										}}
									/>
									<CardContent>
										<Typography variant='body2' color='text.secondary'>
											Обновлено: {t.updatedAt ? new Date(t.updatedAt).toLocaleString() : '—'}
										</Typography>
									</CardContent>
								</CardActionArea>
								<Stack direction={'row'} justifyContent={'flex-end'} p={1}>
									<IconButton size='small' onClick={() => openEditor(t.id)} title='Редактировать'>
										<EditIcon fontSize='small' />
									</IconButton>
									<IconButton size='small' onClick={() => onDelete(t.id)} title='Удалить'>
										<DeleteIcon fontSize='small' />
									</IconButton>
								</Stack>
							</Card>
						</Grid>
					))}
				</Grid>
			</Paper>
		</Box>
	)
}

export default DashboardPage