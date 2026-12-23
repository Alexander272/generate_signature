import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router'
import { toast } from 'react-toastify'
import {
	Box,
	Button,
	FormControlLabel,
	IconButton,
	InputAdornment,
	Paper,
	Stack,
	Switch,
	Table,
	TableBody,
	TableCell,
	TableContainer,
	TableHead,
	TableRow,
	TextField,
	Tooltip,
	Typography,
} from '@mui/material'
import { ChevronRightIcon, EyeIcon, FileSpreadsheetIcon, PlusIcon, RefreshCwIcon, SearchIcon, SquarePenIcon, Trash2Icon } from 'lucide-mui'

import { PageBox } from '@/components/PageBox/PageBox'
import { Breadcrumb } from '@/components/Breadcrumb/Breadcrumb'
import { Confirm } from '@/components/Confirm/Confirm'
import { Fallback } from '@/components/Fallback/Fallback'
import type { IFetchError } from '@/app/types/error'
import { AppRoutes } from '@/pages/router/routes'
import { getDate } from '@/utils/date'
import {
	useDeleteTemplateMutation,
	useGetTemplatesQuery,
	useUpdateTemplateMutation,
} from '@/features/templates/api/templateApiSlice'
import { TemplateFormDialog } from '@/features/templates/components/TemplateFormDialog'
import { TemplatePreviewDialog } from '@/features/templates/components/TemplatePreviewDialog'
import { useDialog } from '@/features/dialog/useDialog'
import type { Template } from '@/features/templates/types/template'

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

export default function TemplatesPage() {
	const navigate = useNavigate()

	const [search, setSearch] = useState('')
	const [activeOnly, setActiveOnly] = useState(false)
	const { data, isLoading, isFetching, isError, error, refetch } = useGetTemplatesQuery({ activeOnly })

	const [updateTemplate] = useUpdateTemplateMutation()
	const [deleteTemplate] = useDeleteTemplateMutation()

	// Создание и превью — глобальные варианты features/dialog, сами компоненты
	// смонтированы внизу страницы; здесь только открытие.
	const templateForm = useDialog('templateForm')
	const templatePreview = useDialog('templatePreview')

	const templates = useMemo(() => {
		const list = data?.data ?? []
		const query = search.trim().toLowerCase()
		if (!query) return list
		return list.filter(tpl => tpl.name.toLowerCase().includes(query))
	}, [data, search])

	const handleToggleActive = async (tpl: Template, active: boolean) => {
		try {
			await updateTemplate({
				id: tpl.id,
				name: tpl.name,
				description: tpl.description,
				blocks: tpl.blocks,
				// Update заменяет шаблон целиком: без этого тоггл активности
				// стирал бы общие значения (defaultValues).
				defaultValues: tpl.defaultValues,
				isActive: active,
			}).unwrap()
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось изменить статус шаблона'))
		}
	}

	const handleDelete = async (tpl: Template) => {
		try {
			await deleteTemplate(tpl.id).unwrap()
			toast.success('Шаблон удалён')
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось удалить шаблон'))
		}
	}

	return (
		<PageBox>
			<Stack spacing={2} sx={{ pb: 3 }}>
				<Stack direction='row' spacing={0.5} sx={{ alignItems: 'center' }}>
					<Breadcrumb to={AppRoutes.Home}>Главная</Breadcrumb>
					<ChevronRightIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
					<Breadcrumb to={AppRoutes.Templates} active>
						Шаблоны
					</Breadcrumb>
				</Stack>

				<Stack direction='row' spacing={2} useFlexGap sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
					<Typography variant='h5' sx={{ fontWeight: 600, mr: 'auto' }}>
						Шаблоны подписей
					</Typography>

					<TextField
						size='small'
						placeholder='Поиск по названию'
						value={search}
						onChange={e => setSearch(e.target.value)}
						sx={{ minWidth: 220 }}
						slotProps={{
							input: {
								startAdornment: (
									<InputAdornment position='start'>
										<SearchIcon sx={{ fontSize: 18 }} />
									</InputAdornment>
								),
							},
						}}
					/>
					<FormControlLabel
						control={<Switch checked={activeOnly} onChange={e => setActiveOnly(e.target.checked)} />}
						label='Только активные'
					/>
					<Button variant='contained' startIcon={<PlusIcon sx={{ fontSize: 18 }} />} onClick={() => templateForm.open({ mode: 'create' })}>
						Создать шаблон
					</Button>
				</Stack>

				{isLoading || (isFetching && !data) ? (
					<Fallback />
				) : isError ? (
					<Paper variant='outlined' sx={{ p: 3 }}>
						<Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
							<Typography color='error'>Не удалось загрузить шаблоны.</Typography>
							<Typography variant='body2' color='text.secondary'>
								{errorMessage(error, 'Проверьте, что бэкенд запущен и база доступна.')}
							</Typography>
							<Button
								variant='outlined'
								startIcon={<RefreshCwIcon sx={{ fontSize: 16 }} />}
								onClick={() => refetch()}
							>
								Повторить
							</Button>
						</Stack>
					</Paper>
				) : templates.length === 0 ? (
					<Paper variant='outlined' sx={{ p: 4 }}>
						<Stack spacing={1.5} sx={{ alignItems: 'flex-start' }}>
							<Typography sx={{ fontWeight: 600 }}>Шаблоны ещё не созданы</Typography>
							<Typography variant='body2' color='text.secondary'>
								Создайте первый шаблон — пустой, а потом соберите его из блоков в конструкторе.
							</Typography>
							<Button variant='contained' onClick={() => templateForm.open({ mode: 'create' })}>
								Создать шаблон
							</Button>
						</Stack>
					</Paper>
				) : (
					<TableContainer component={Paper} variant='outlined'>
						<Table size='small'>
							<TableHead>
								<TableRow>
									<TableCell>Название</TableCell>
									<TableCell>Описание</TableCell>
									<TableCell sx={{ width: 130 }}>Активен</TableCell>
									<TableCell sx={{ width: 120 }}>Обновлён</TableCell>
									<TableCell sx={{ width: 170 }}>Действия</TableCell>
								</TableRow>
							</TableHead>
							<TableBody>
								{templates.map(tpl => (
									<TableRow key={tpl.id} hover>
										<TableCell sx={{ fontWeight: 600 }}>{tpl.name}</TableCell>
										<TableCell sx={{ color: 'text.secondary', maxWidth: 320 }}>
											<Box sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
												{tpl.description || '—'}
											</Box>
										</TableCell>
										<TableCell>
											<Switch
												checked={tpl.isActive}
												onChange={e => handleToggleActive(tpl, e.target.checked)}
												slotProps={{ input: { 'aria-label': 'Активность шаблона' } }}
											/>
										</TableCell>
										<TableCell>{getDate(tpl.updatedAt)}</TableCell>
										<TableCell>
											<Stack direction='row' spacing={0.5}>
												<Tooltip title='Предпросмотр'>
													<IconButton size='small' onClick={() => templatePreview.open({ id: tpl.id, title: tpl.name })}>
														<EyeIcon sx={{ fontSize: 18 }} />
													</IconButton>
												</Tooltip>
												<Tooltip title='Открыть в конструкторе'>
													<IconButton
														size='small'
														onClick={() => navigate(`${AppRoutes.Constructor}?templateId=${tpl.id}`)}
													>
														<SquarePenIcon sx={{ fontSize: 18 }} />
													</IconButton>
												</Tooltip>
												<Tooltip title='Сгенерировать подписи'>
													<IconButton
														size='small'
														onClick={() => navigate(`${AppRoutes.Generator}?templateId=${tpl.id}`)}
													>
														<FileSpreadsheetIcon sx={{ fontSize: 18 }} />
													</IconButton>
												</Tooltip>
												<Confirm
													confirmText={`Удалить шаблон «${tpl.name}»? Сгенерированные по нему подписи останутся, записи реестра будут удалены.`}
													buttonComponent={
														<Tooltip title='Удалить'>
															<IconButton size='small' color='error'>
																<Trash2Icon sx={{ fontSize: 18 }} />
															</IconButton>
														</Tooltip>
													}
													onClick={() => handleDelete(tpl)}
												/>
											</Stack>
										</TableCell>
									</TableRow>
								))}
							</TableBody>
						</Table>
					</TableContainer>
				)}
			</Stack>

			<TemplateFormDialog />
			<TemplatePreviewDialog />
		</PageBox>
	)
}
