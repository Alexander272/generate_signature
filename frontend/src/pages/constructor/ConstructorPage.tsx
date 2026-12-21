import { useEffect, useMemo, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { toast } from 'react-toastify'
import {
	Alert,
	Autocomplete,
	Box,
	Button,
	Chip,
	FormControlLabel,
	Paper,
	Stack,
	Switch,
	TextField,
	ToggleButton,
	ToggleButtonGroup,
	Typography,
} from '@mui/material'
import { ChevronRightIcon, EyeIcon, PlusIcon, SaveIcon } from 'lucide-mui'

import { PageBox } from '@/components/PageBox/PageBox'
import { Breadcrumb } from '@/components/Breadcrumb/Breadcrumb'
import { Fallback } from '@/components/Fallback/Fallback'
import type { IFetchError } from '@/app/types/error'
import { AppRoutes } from '@/pages/router/routes'
import type { BrickLevel, BrickSpec, FieldSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import {
	useCreateTemplateMutation,
	useGetBricksQuery,
	useGetTemplateByIdQuery,
	useGetTemplatesQuery,
	usePreviewBlocksMutation,
	useUngroupBlockMutation,
	useUpdateTemplateMutation,
} from '@/features/templates/api/templateApiSlice'
import { BlockEditor } from '@/features/constructor/components/BlockEditor'
import { collectUsedFieldKeys, createBlock, flattenBlocks, sampleValuesFor } from '@/features/constructor/utils/blocks'

const CATEGORY_LABELS: Record<string, string> = {
	blocks: 'Готовые блоки',
	layout: 'Раскладка',
	text: 'Текст',
	contacts: 'Контакты',
	media: 'Медиа',
}
const CATEGORY_ORDER = ['blocks', 'layout', 'text', 'contacts', 'media']

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

export default function ConstructorPage() {
	const [searchParams, setSearchParams] = useSearchParams()
	const templateId = searchParams.get('templateId')

	const { data: bricksData, isLoading: bricksLoading, isError: bricksIsError, error: bricksError, refetch: refetchBricks } =
		useGetBricksQuery()
	const { data: templatesData } = useGetTemplatesQuery({})
	const { data: templateData } = useGetTemplateByIdQuery(templateId ?? '', { skip: !templateId })

	const [createTemplate] = useCreateTemplateMutation()
	const [updateTemplate] = useUpdateTemplateMutation()
	const [previewBlocks] = usePreviewBlocksMutation()
	const [ungroupBlock, { isLoading: ungrouping }] = useUngroupBlockMutation()

	const [mode, setMode] = useState<BrickLevel>('simple')
	const [name, setName] = useState('')
	const [description, setDescription] = useState('')
	const [isActive, setIsActive] = useState(true)
	const [blocks, setBlocks] = useState<TemplateBlock[]>([])

	const loadedForRef = useRef<string | null>(null)
	useEffect(() => {
		const tpl = templateData?.data
		if (tpl && loadedForRef.current !== tpl.id) {
			loadedForRef.current = tpl.id
			setName(tpl.name)
			setDescription(tpl.description)
			setIsActive(tpl.isActive)
			setBlocks(JSON.parse(JSON.stringify(tpl.blocks ?? [])) as TemplateBlock[])
		}
	}, [templateData])

	const bricks = useMemo(() => bricksData?.data.bricks ?? [], [bricksData])
	const bricksByName = useMemo(() => new Map(bricks.map(b => [b.name, b])), [bricks])

	// Поля для пикера привязок: предзаполненные с бэкенда + пользовательские
	// переменные, уже встретившиеся в текущем черновике.
	const pickerFields = useMemo<FieldSpec[]>(() => {
		const predefined = bricksData?.data.fields ?? []
		const known = new Set(predefined.map(f => f.key))
		const custom: FieldSpec[] = collectUsedFieldKeys(blocks)
			.filter(key => !known.has(key))
			.map(key => ({ key, label: key, group: 'template', type: 'string' as const }))
		return [...predefined, ...custom]
	}, [bricksData, blocks])

	const sampleValues = useMemo(() => sampleValuesFor(pickerFields), [pickerFields])

	// --- живое предпросмотрение с дебаунсом ---
	const [previewHtml, setPreviewHtml] = useState('')
	const [previewError, setPreviewError] = useState<string | null>(null)
	const [previewLoading, setPreviewLoading] = useState(false)
	const blocksKey = JSON.stringify(blocks)
	const valuesKey = JSON.stringify(sampleValues)

	useEffect(() => {
		if (!bricksData) return
		let cancelled = false
		setPreviewLoading(true)
		const timer = setTimeout(async () => {
			try {
				const html = await previewBlocks({
					blocks: JSON.parse(blocksKey) as TemplateBlock[],
					values: JSON.parse(valuesKey) as Record<string, unknown>,
				}).unwrap()
				if (!cancelled) {
					setPreviewHtml(html)
					setPreviewError(null)
				}
			} catch (err) {
				if (!cancelled) setPreviewError(errorMessage(err, 'Не удалось сформировать предпросмотр'))
			} finally {
				if (!cancelled) setPreviewLoading(false)
			}
		}, 500)
		return () => {
			cancelled = true
			clearTimeout(timer)
		}
	}, [blocksKey, valuesKey, bricksData, previewBlocks])

	// --- палитра ---
	const paletteBricks = mode === 'simple' ? bricks.filter(b => b.level === 'simple') : bricks
	const paletteGroups = useMemo(() => {
		const groups = new Map<string, BrickSpec[]>()
		for (const brick of paletteBricks) {
			const list = groups.get(brick.category) ?? []
			list.push(brick)
			groups.set(brick.category, list)
		}
		return CATEGORY_ORDER.filter(c => groups.has(c)).map(category => ({
			category,
			label: CATEGORY_LABELS[category] ?? category,
			items: groups.get(category) ?? [],
		}))
	}, [paletteBricks])

	const hasAdvancedBlocks = useMemo(
		() => flattenBlocks(blocks).some(b => bricksByName.get(b.brick)?.level === 'advanced'),
		[blocks, bricksByName],
	)

	// --- действия с блоками верхнего уровня ---
	const replaceBlock = (index: number, next: TemplateBlock) =>
		setBlocks(prev => prev.map((b, i) => (i === index ? next : b)))
	const removeBlock = (index: number) => setBlocks(prev => prev.filter((_, i) => i !== index))
	const moveBlock = (index: number, dir: -1 | 1) =>
		setBlocks(prev => {
			const next = [...prev]
			const target = index + dir
			if (target < 0 || target >= next.length) return prev
			;[next[index], next[target]] = [next[target], next[index]]
			return next
		})

	const handleUngroup = async (index: number) => {
		try {
			const res = await ungroupBlock(blocks[index]).unwrap()
			replaceBlock(index, res.data)
			toast.success('Блок разгруппирован в кирпичики')
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось разгруппировать блок'))
		}
	}

	const handleNew = () => {
		loadedForRef.current = null
		setName('')
		setDescription('')
		setIsActive(true)
		setBlocks([])
		setSearchParams({})
	}

	const handleSave = async () => {
		if (!name.trim()) {
			toast.error('Укажите название шаблона')
			return
		}
		try {
			if (templateId) {
				await updateTemplate({ id: templateId, name: name.trim(), description, blocks, isActive }).unwrap()
				toast.success('Шаблон сохранён')
			} else {
				const res = await createTemplate({ name: name.trim(), description, blocks, isActive }).unwrap()
				loadedForRef.current = res.data.id
				setSearchParams({ templateId: res.data.id })
				toast.success('Шаблон создан')
			}
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось сохранить шаблон'))
		}
	}

	if (bricksLoading) return <Fallback />
	if (bricksIsError) {
		return (
			<PageBox>
				<Paper variant='outlined' sx={{ p: 3 }}>
					<Stack spacing={2} sx={{ alignItems: 'flex-start' }}>
						<Typography color='error'>Не удалось загрузить каталог кирпичиков.</Typography>
						<Typography variant='body2' color='text.secondary'>
							{errorMessage(bricksError, 'Проверьте, что бэкенд запущен.')}
						</Typography>
						<Button variant='outlined' onClick={() => refetchBricks()}>
							Повторить
						</Button>
					</Stack>
				</Paper>
			</PageBox>
		)
	}

	const templateOptions = templatesData?.data ?? []
	const selectedTemplate = templateOptions.find(t => t.id === templateId) ?? null

	return (
		<PageBox>
			<Stack spacing={2} sx={{ pb: 3 }}>
				<Stack direction='row' spacing={0.5} sx={{ alignItems: 'center' }}>
					<Breadcrumb to={AppRoutes.Home}>Главная</Breadcrumb>
					<ChevronRightIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
					<Breadcrumb to={AppRoutes.Constructor} active>
						Конструктор
					</Breadcrumb>
				</Stack>

				<Stack direction='row' spacing={2} useFlexGap sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
					<Typography variant='h5' sx={{ fontWeight: 600, mr: 'auto' }}>
						Конструктор шаблонов
					</Typography>
					<ToggleButtonGroup
						size='small'
						exclusive
						value={mode}
						onChange={(_, next: BrickLevel | null) => next && setMode(next)}
					>
						<ToggleButton value='simple'>Простой</ToggleButton>
						<ToggleButton value='advanced'>Конструктор</ToggleButton>
					</ToggleButtonGroup>
					<Button variant='contained' startIcon={<SaveIcon sx={{ fontSize: 18 }} />} onClick={handleSave}>
						Сохранить
					</Button>
				</Stack>

				{mode === 'simple' && hasAdvancedBlocks && (
					<Alert severity='warning'>
						В шаблоне есть кирпичики расширенного режима. Они сохранятся и будут рендериться,
						но в простой палитре недоступны — переключитесь в режим «Конструктор», чтобы их редактировать.
					</Alert>
				)}

				<Paper variant='outlined' sx={{ p: 2 }}>
					<Stack spacing={2} direction={{ xs: 'column', md: 'row' }}>
						<Autocomplete
							sx={{ minWidth: { md: 280 } }}
							size='small'
							options={templateOptions}
							getOptionLabel={option => option.name}
							isOptionEqualToValue={(a, b) => a.id === b.id}
							value={selectedTemplate}
							onChange={(_, next) => {
								loadedForRef.current = null
								setSearchParams(next ? { templateId: next.id } : {})
							}}
							renderInput={params => <TextField {...params} label='Существующий шаблон' placeholder='Выберите шаблон' />}
						/>
						<Button variant='outlined' startIcon={<PlusIcon sx={{ fontSize: 16 }} />} onClick={handleNew}>
							Новый шаблон
						</Button>
						<TextField
							size='small'
							label='Название'
							required
							value={name}
							onChange={e => setName(e.target.value)}
							sx={{ flexGrow: 1 }}
						/>
						<TextField
							size='small'
							label='Описание'
							value={description}
							onChange={e => setDescription(e.target.value)}
							sx={{ flexGrow: 1 }}
						/>
						<FormControlLabel
							control={<Switch checked={isActive} onChange={e => setIsActive(e.target.checked)} />}
							label='Активен'
						/>
					</Stack>
				</Paper>

				<Box
					sx={{
						display: 'grid',
						gridTemplateColumns: { xs: '1fr', lg: '320px minmax(0, 1fr) 400px' },
						gap: 2,
						alignItems: 'start',
					}}
				>
					{/* Палитра */}
					<Paper variant='outlined' sx={{ p: 1.5, position: { lg: 'sticky' }, top: 16 }}>
						<Stack spacing={2}>
							<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
								{mode === 'simple' ? 'Готовые блоки' : 'Все кирпичики'}
							</Typography>
							{paletteGroups.map(group => (
								<Stack key={group.category} spacing={1}>
									<Typography variant='caption' color='text.secondary' sx={{ fontWeight: 600, textTransform: 'uppercase' }}>
										{group.label}
									</Typography>
									{group.items.map(spec => (
										<Paper key={spec.name} variant='outlined' sx={{ p: 1.25 }}>
											<Stack spacing={1}>
												<Stack direction='row' spacing={1} sx={{ alignItems: 'center' }}>
													<Typography variant='body2' sx={{ fontWeight: 600 }}>
														{spec.title}
													</Typography>
													<Chip size='small' variant='outlined' label={spec.level === 'simple' ? 'блок' : 'кирпичик'} />
												</Stack>
												<Typography variant='caption' color='text.secondary'>
													{spec.description}
												</Typography>
												<Button
													size='small'
													variant='outlined'
													startIcon={<PlusIcon sx={{ fontSize: 16 }} />}
													onClick={() => setBlocks(prev => [...prev, createBlock(spec)])}
												>
													Добавить
												</Button>
											</Stack>
										</Paper>
									))}
								</Stack>
							))}
							{paletteGroups.length === 0 && (
								<Typography variant='body2' color='text.secondary'>
									В этом режиме палитра пуста.
								</Typography>
							)}
						</Stack>
					</Paper>

					{/* Канвас */}
					<Stack spacing={1.5}>
						{blocks.length === 0 ? (
							<Paper variant='outlined' sx={{ p: 4 }}>
								<Stack spacing={1} sx={{ alignItems: 'center' }}>
									<Typography sx={{ fontWeight: 600 }}>Блоки пока не добавлены</Typography>
									<Typography variant='body2' color='text.secondary' align='center'>
										Выберите блок или кирпичик в палитре слева — он появится здесь и сразу попадёт в предпросмотр.
									</Typography>
								</Stack>
							</Paper>
						) : (
							blocks.map((block, index) => (
								<BlockEditor
									key={block.instanceId}
									block={block}
									bricks={bricks}
									bricksByName={bricksByName}
									fields={pickerFields}
									mode={mode}
									onChange={next => replaceBlock(index, next)}
									onRemove={() => removeBlock(index)}
									onMoveUp={index > 0 ? () => moveBlock(index, -1) : undefined}
									onMoveDown={index < blocks.length - 1 ? () => moveBlock(index, 1) : undefined}
									onUngroup={mode === 'advanced' && block.brick === 'identityCard' ? () => handleUngroup(index) : undefined}
									ungrouping={ungrouping}
								/>
							))
						)}
					</Stack>

					{/* Предпросмотр */}
					<Paper
						variant='outlined'
						sx={{ p: 1.5, position: { lg: 'sticky' }, top: 16, bgcolor: 'background.paper' }}
					>
						<Stack spacing={1}>
							<Stack direction='row' spacing={1} sx={{ alignItems: 'center' }}>
								<EyeIcon sx={{ fontSize: 18, color: 'primary.main' }} />
								<Typography variant='subtitle2' sx={{ fontWeight: 600 }}>
									Предпросмотр
								</Typography>
								{previewLoading && (
									<Typography variant='caption' color='text.secondary'>
										обновляется…
									</Typography>
								)}
							</Stack>
							{previewError ? (
								<Typography variant='body2' color='error'>
									{previewError}
								</Typography>
							) : null}
							{previewHtml ? (
								<iframe
									title='Предпросмотр подписи'
									sandbox=''
									srcDoc={previewHtml}
									style={{ width: '100%', height: 520, border: '1px solid #e1e4e8', borderRadius: 8, background: '#fff' }}
								/>
							) : (
								<Typography variant='body2' color='text.secondary'>
									{previewError ? 'Предпросмотр недоступен при текущих параметрах блоков.' : 'Добавьте блок — здесь появится живое превью с демо-данными.'}
								</Typography>
							)}
						</Stack>
					</Paper>
				</Box>
			</Stack>
		</PageBox>
	)
}
