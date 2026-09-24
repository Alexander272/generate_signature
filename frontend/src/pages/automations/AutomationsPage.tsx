import { useMemo, useState } from 'react'
import {
	Alert,
	Autocomplete,
	Box,
	Button,
	Dialog,
	DialogContent,
	DialogTitle,
	IconButton,
	Menu,
	MenuItem,
	Paper,
	Stack,
	Step,
	StepLabel,
	Stepper,
	Table,
	TableBody,
	TableCell,
	TableContainer,
	TableHead,
	TableRow,
	TextField,
	Typography,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import DownloadIcon from '@mui/icons-material/Download'
import MoreVertIcon from '@mui/icons-material/MoreVert'
import UploadFileIcon from '@mui/icons-material/UploadFile'

import { BoxFallback } from '@/components/Fallback/BoxFallback'
import {
	useCreateGenerationMutation,
	useDeleteGenerationMutation,
	useGetGenerationByIdQuery,
	useGetGenerationsQuery,
	useGetTemplateByIdQuery,
	useGetTemplatesQuery,
	useRenderGenerationMutation,
} from '@/features/constructor/api/templateApiSlice'
import type { GenerationDetail, TemplateVariable } from '@/features/constructor/types/block'

type ParsedFile = { headers: string[]; rows: Record<string, string>[] }

const SEPARATORS = [';', ',']

// Парсер CSV: угадывает разделитель по первой строке.
function parseCsv(text: string): ParsedFile {
	const lines = text.split(/\r?\n/).map(l => l.trim()).filter(l => l.length > 0)
	if (!lines.length) return { headers: [], rows: [] }

	const sep = SEPARATORS.find(s => lines[0].includes(s)) ?? ';'
	const split = (line: string) => line.split(sep).map(c => c.trim().replace(/^"(.*)"$/, '$1'))

	const headers = split(lines[0])
	const rows: Record<string, string>[] = []
	for (let i = 1; i < lines.length; i++) {
		const cells = split(lines[i])
		if (!cells[0]) continue
		const rec: Record<string, string> = {}
		headers.forEach((h, idx) => (rec[h] = cells[idx] ?? ''))
		rows.push(rec)
	}
	return { headers, rows }
}

function toBoolValue(v: string): unknown {
	if (v.toLowerCase() === 'true' || v === '1' || v.toLowerCase() === 'да' || v.toLowerCase() === 'yes') return true
	if (v === '' || v.toLowerCase() === 'false' || v === '0') return false
	return v
}

function valueFor(varSchema: TemplateVariable | undefined, raw: string): unknown {
	if (!raw) return ''
	if (varSchema?.type === 'boolean') return toBoolValue(raw)
	if (varSchema?.type === 'number') {
		const n = Number(raw)
		return Number.isNaN(n) ? raw : n
	}
	return raw
}

const steps = ['Шаблон и CSV', 'Маппинг колонок', 'Готово']

export const AutomationsPage = () => {
	const { data: listData, isLoading } = useGetGenerationsQuery()
	const generations = listData?.data ?? []

	const [open, setOpen] = useState(false)

	return (
		<Box p={3} bgcolor='#F8F9FA' minHeight='100%'>
			<Paper sx={{ p: 3, borderRadius: 2, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
				<Stack direction={'row'} justifyContent={'space-between'} alignItems={'center'} mb={3}>
					<Typography variant='h5' fontWeight={700}>
						Автоматизации
					</Typography>
					<Button variant='contained' startIcon={<AddIcon />} onClick={() => setOpen(true)}>
						Новая автоматизация
					</Button>
				</Stack>

				{isLoading && <BoxFallback />}

				{!isLoading && generations.length === 0 && (
					<Typography color='text.secondary'>
						Автоматизаций пока нет. Создайте набор данных (CSV) для массовой генерации подписей.
					</Typography>
				)}

				{generations.map(item => (
					<GenerationCard key={item.id} item={item} />
				))}
			</Paper>

			<CreateDialog open={open} onClose={() => setOpen(false)} />
		</Box>
	)
}

const GenerationCard = ({ item }: { item: { id: number; name: string; templateName: string; rowsCount: number; createdAt: string } }) => {
	const [render] = useRenderGenerationMutation()
	const [remove] = useDeleteGenerationMutation()
	const [anchor, setAnchor] = useState<null | HTMLElement>(null)
	const [detailsId, setDetailsId] = useState<number | null>(null)
	const { data: detailsData, isFetching } = useGetGenerationByIdQuery(detailsId as number, { skip: !detailsId })

	return (
		<Paper variant='outlined' sx={{ p: 2, mb: 2, borderRadius: 2 }}>
			<Stack direction={'row'} alignItems={'center'} spacing={2}>
				<Box flexGrow={1}>
					<Typography fontWeight={600}>{item.name}</Typography>
					<Typography variant='body2' color='text.secondary'>
						{item.templateName} · строк: {item.rowsCount} · {new Date(item.createdAt).toLocaleString()}
					</Typography>
				</Box>
				<Button size='small' startIcon={<DownloadIcon />} variant='outlined' onClick={() => void render(item.id)}>
					Скачать ZIP
				</Button>
				<IconButton size='small' onClick={e => setAnchor(e.currentTarget)}>
					<MoreVertIcon fontSize='small' />
				</IconButton>
				<Menu anchorEl={anchor} open={Boolean(anchor)} onClose={() => setAnchor(null)}>
					<MenuItem
						onClick={() => {
							setDetailsId(item.id)
							setAnchor(null)
						}}
					>
						Просмотр данных
					</MenuItem>
					<MenuItem
						onClick={() => {
							void remove(item.id)
							setAnchor(null)
						}}
					>
						Удалить
					</MenuItem>
				</Menu>
			</Stack>

			<Dialog open={Boolean(detailsId)} onClose={() => setDetailsId(null)} maxWidth='md' fullWidth>
				<DialogTitle>Данные набора «{item.name}»</DialogTitle>
				<DialogContent>
					{isFetching ? <BoxFallback /> : <DataTable detail={detailsData?.data} />}
				</DialogContent>
			</Dialog>
		</Paper>
	)
}

const DataTable = ({ detail }: { detail?: GenerationDetail }) => {
	if (!detail) return null
	const rows = Array.isArray(detail.data) ? (detail.data as Record<string, unknown>[]) : []
	const headers = detail.headers?.length ? detail.headers : rows[0] ? Object.keys(rows[0]) : []
	return (
		<TableContainer component={Paper} variant='outlined'>
			<Table size='small'>
				<TableHead>
					<TableRow>
						<TableCell>#</TableCell>
						{headers.map(h => (
							<TableCell key={h}>{h}</TableCell>
						))}
					</TableRow>
				</TableHead>
				<TableBody>
					{rows.slice(0, 50).map((row, i) => (
						<TableRow key={i}>
							<TableCell>{i + 1}</TableCell>
							{headers.map(h => (
								<TableCell key={h}>{String(row[h] ?? '')}</TableCell>
							))}
						</TableRow>
					))}
				</TableBody>
			</Table>
		</TableContainer>
	)
}

const CreateDialog = ({ open, onClose }: { open: boolean; onClose: () => void }) => {
	const { data: templates } = useGetTemplatesQuery()
	const templateList = templates?.data ?? []
	const [templateId, setTemplateId] = useState<number | null>(null)
	const { data: templateData } = useGetTemplateByIdQuery(templateId as number, { skip: !templateId })
	const templateVars = templateData?.data?.variables ?? []

	const [activeStep, setActiveStep] = useState(0)
	const [fileContent, setFileContent] = useState('')
	const [fileName, setFileName] = useState('')
	const [setName, setSetName] = useState('')
	const [mapping, setMapping] = useState<Record<string, string>>({})
	const [error, setError] = useState('')
	const [saving, setSaving] = useState(false)

	const [createGeneration] = useCreateGenerationMutation()
	const [renderGeneration] = useRenderGenerationMutation()

	const parsed: ParsedFile = useMemo(() => (fileContent ? parseCsv(fileContent) : { headers: [], rows: [] }), [fileContent])

	const onFile = (file: File) => {
		setFileName(file.name)
		const reader = new FileReader()
		reader.onload = () => setFileContent(String(reader.result ?? ''))
		reader.readAsText(file)
	}

	const nextStep = () => {
		setError('')
		if (activeStep === 0) {
			if (!templateId) {
				setError('Выберите шаблон')
				return
			}
			if (!parsed.headers.length) {
				setError('Загрузите корректный CSV файл')
				return
			}
			// автоподбор маппинга по совпадению ключей
			const auto: Record<string, string> = {}
			for (const col of parsed.headers) {
				const match = templateVars.find(v => col.toLowerCase().includes(v.key.toLowerCase()) || v.key.toLowerCase().includes(col.toLowerCase()))
				auto[col] = match?.key ?? ''
			}
			setMapping(auto)
		}
		setActiveStep(s => Math.min(s + 1, steps.length - 1))
	}

	const saveHandler = async () => {
		if (!templateId) return
		setError('')
		const mappedRows = parsed.rows.map(row => {
			const rec: Record<string, unknown> = {}
			for (const [col, varKey] of Object.entries(mapping)) {
				if (!varKey) continue
				const schema = templateVars.find(v => v.key === varKey)
				rec[varKey] = valueFor(schema, row[col] ?? '')
			}
			return rec
		})

		setSaving(true)
		try {
			const res = await createGeneration({
				templateId,
				name: setName || fileName || `Набор ${new Date().toLocaleDateString()}`,
				headers: parsed.headers,
				data: mappedRows,
			}).unwrap()
			await renderGeneration(Number(res.id)).unwrap()
			onClose()
			setActiveStep(0)
			setTemplateId(null)
			setFileContent('')
			setSetName('')
		} catch {
			setError('Не удалось сохранить набор данных')
		} finally {
			setSaving(false)
		}
	}

	const close = () => {
		onClose()
		setActiveStep(0)
		setError('')
	}

	return (
		<Dialog open={open} onClose={close} maxWidth='md' fullWidth>
			<DialogTitle>Новая автоматизация</DialogTitle>
			<DialogContent>
				<Stepper activeStep={activeStep} sx={{ mb: 3, mt: 1 }}>
					{steps.map(l => (
						<Step key={l}>
							<StepLabel>{l}</StepLabel>
						</Step>
					))}
				</Stepper>

				{activeStep === 0 && (
					<Stack spacing={2}>
						<Autocomplete
							options={templateList}
							getOptionLabel={t => t.name}
							value={templateList.find(t => t.id === templateId) ?? null}
							onChange={(_, v) => setTemplateId(v?.id ?? null)}
							renderInput={params => <TextField {...params} label='Шаблон' />}
						/>
						<Button variant='outlined' component='label' startIcon={<UploadFileIcon />} sx={{ alignSelf: 'flex-start' }}>
							{fileName || 'Загрузить CSV'}
							<input
								type='file'
								accept='.csv,text/csv'
								hidden
								onChange={e => {
									const f = e.target.files?.[0]
									if (f) onFile(f)
								}}
							/>
						</Button>
						{parsed.headers.length > 0 && (
							<Typography variant='caption' color='text.secondary'>
								Найдено колонок: {parsed.headers.join(', ')} · строк: {parsed.rows.length}
							</Typography>
						)}
					</Stack>
				)}

				{activeStep === 1 && (
					<Stack spacing={2}>
						<Typography variant='body2' color='text.secondary'>
							Свяжите каждую колонку CSV с переменной шаблона.
						</Typography>
						{parsed.headers.map(col => (
							<Stack key={col} direction={'row'} spacing={2} alignItems={'center'}>
								<TextField size='small' value={col} disabled sx={{ flexGrow: 1 }} label='Колонка CSV' />
								<Autocomplete
									size='small'
									options={templateVars}
									getOptionLabel={(v: TemplateVariable) => v.label || v.key}
									value={templateVars.find(v => v.key === mapping[col]) ?? null}
									onChange={(_, v) => setMapping(m => ({ ...m, [col]: v?.key ?? '' }))}
									renderInput={params => <TextField {...params} label='Переменная шаблона' />}
									sx={{ flexGrow: 2 }}
								/>
							</Stack>
						))}
						<TextField
							size='small'
							label='Название набора'
							value={setName}
							onChange={e => setSetName(e.target.value)}
							sx={{ maxWidth: 320 }}
						/>
					</Stack>
				)}

				{activeStep === 2 && (
					<Stack spacing={2}>
						<Typography variant='body2'>
							Будет сохранён набор из <b>{parsed.rows.length}</b> подписей и сразу скачан ZIP-архив.
						</Typography>
						{parsed.rows.length > 0 && (
							<TableContainer component={Paper} variant='outlined'>
								<Table size='small'>
									<TableHead>
										<TableRow>
											<TableCell>#</TableCell>
											{parsed.headers.slice(0, 6).map(h => (
												<TableCell key={h}>{h}</TableCell>
											))}
										</TableRow>
									</TableHead>
									<TableBody>
										{parsed.rows.slice(0, 5).map((row, i) => (
											<TableRow key={i}>
												<TableCell>{i + 1}</TableCell>
												{parsed.headers.slice(0, 6).map(h => (
													<TableCell key={h}>{row[h]}</TableCell>
												))}
											</TableRow>
										))}
									</TableBody>
								</Table>
							</TableContainer>
						)}
					</Stack>
				)}

				{error && (
					<Alert severity='error' sx={{ mt: 2 }}>
						{error}
					</Alert>
				)}

				<Stack direction={'row'} spacing={2} mt={3} justifyContent={'flex-end'}>
					<Button variant='outlined' disabled={activeStep === 0} onClick={() => setActiveStep(s => s - 1)}>
						Назад
					</Button>
					{activeStep < steps.length - 1 ? (
						<Button variant='contained' onClick={nextStep}>
							Далее
						</Button>
					) : (
						<Button variant='contained' disabled={saving} onClick={() => void saveHandler()}>
							{saving ? 'Сохранение…' : 'Сохранить и скачать'}
						</Button>
					)}
				</Stack>
			</DialogContent>
		</Dialog>
	)
}

export default AutomationsPage