import { useEffect, useMemo, useRef, useState, type ChangeEvent } from 'react'
import { useSearchParams } from 'react-router'
import { Button, Paper, Stack, Typography } from '@mui/material'
import { RefreshCwIcon } from 'lucide-mui'

import type { Template } from '@/features/templates/types/template'
import type { FieldSpec } from '@/features/templates/types/brick'
import type { BatchResult, GridRow } from '../types'
import { AppRoutes } from '@/pages/router/routes'
import { cleanValues, hasValues, initialValues, normalizeRowValues, pickKeyField } from '../utils/values'
import { useGeneration } from '../hooks/useGeneration'
import { useGetTemplateFieldsQuery } from '../api/generatorApiSlice'
import { useGetTemplatesQuery } from '@/features/templates/api/templateApiSlice'
import { Fallback } from '@/components/Fallback/Fallback'
import { Header } from '../components/Header'
import { GeneratorGrid } from '../components/GeneratorGrid'
import { Preview } from '../components/Preview/Preview'
import { GenerationResult } from '../components/GenerationResult'

// Черновик строк грида в localStorage по шаблону: введённое до генерации
// не теряется при перезагрузке страницы. После генерации те же строки уже
// лежат на бэке профилями SignatureData — черновик остаётся локальной копией.
const draftKey = (templateId: string) => `generator:draft:${templateId}`

const loadDraft = (templateId: string): GridRow[] | null => {
	try {
		const raw = localStorage.getItem(draftKey(templateId))
		if (!raw) return null
		const parsed: unknown = JSON.parse(raw)
		if (!Array.isArray(parsed)) return null
		const rows = parsed.filter(
			(row): row is GridRow => typeof row === 'object' && row !== null && !Array.isArray(row),
		)
		return rows.length > 0 ? rows : null
	} catch {
		return null
	}
}

export const Generator = () => {
	const [searchParams] = useSearchParams()
	// Выбранный шаблон: ?templateId= из адресной строки, иначе первый активный.
	const [selectedId, setSelectedId] = useState<string | null>(() => searchParams.get('templateId'))

	const {
		data: templatesData,
		isLoading: templatesLoading,
		isError: templatesError,
		refetch,
	} = useGetTemplatesQuery({ activeOnly: true })
	const templates = templatesData?.data ?? []
	const selected: Template | null = templates.find(tpl => tpl.id === selectedId) ?? templates[0] ?? null

	// Колонки грида — ТОЛЬКО поля, реально используемые в шаблоне:
	// GET /templates/:id/fields -> fields (не availableFields — это каталог
	// пикера редактора). Дефолты полей подмешаны бэком из шаблона.
	// Странице поля нужны для инициализации строк и keyField; сам грид
	// запрашивает их же по templateId (кэш RTK один на оба хука).
	const { data: fieldsData, isLoading: fieldsLoading } = useGetTemplateFieldsQuery(selected?.id ?? '', {
		skip: !selected,
	})
	const fields: FieldSpec[] = fieldsData?.data.fields ?? []

	const [rows, setRows] = useState<GridRow[]>([])
	const [previewRowIndex, setPreviewRowIndex] = useState(0)
	const [result, setResult] = useState<BatchResult | null>(null)

	// Инициализация грида при смене шаблона/полей: одна строка с дефолтами
	// полей (общие company-значения уже подставлены), результат сбрасывается.
	// Сигнатура на ref, чтобы рефетч тех же полей не затирал введённое.
	const initSignatureRef = useRef('')
	useEffect(() => {
		if (!selected || fieldsLoading) return
		const signature = `${selected.id}|${fields.map(f => `${f.key}=${f.default ?? ''}`).join('|')}`
		if (initSignatureRef.current === signature) return
		initSignatureRef.current = signature
		// Черновик этого шаблона восстанавливаем, если остался с прошлого визита;
		// значения приводим к типам колонок (старые черновики хранили всё строками).
		const draft = loadDraft(selected.id)
		setRows(draft ? draft.map(row => normalizeRowValues(row, fields)) : [initialValues(fields)])
		setPreviewRowIndex(0)
		setResult(null)
	}, [selected, fields, fieldsLoading])

	// Автосейв черновика: только после инициализации строк этого шаблона
	// (initSignatureRef), чтобы чужие строки не уехали под новый ключ.
	useEffect(() => {
		if (!selected || rows.length === 0) return
		if (!initSignatureRef.current.startsWith(`${selected.id}|`)) return
		try {
			localStorage.setItem(draftKey(selected.id), JSON.stringify(rows))
		} catch {
			// переполненная/недоступная localStorage — черновик не критичен
		}
	}, [rows, selected])

	// Ключ файла для бэка; подпись под кнопкой грид выводит сам из полей.
	const keyField = useMemo(() => pickKeyField(fields), [fields])

	const cleanedRows = useMemo(() => rows.map(row => cleanValues(row)).filter(hasValues), [rows])
	const previewValues = useMemo(() => cleanValues(rows[previewRowIndex] ?? rows[0] ?? {}), [rows, previewRowIndex])

	const generation = useGeneration({
		template: selected,
		cleanedRows,
		keyField,
		onResult: setResult,
	})

	const handleSelectTemplate = (template: Template | undefined) => {
		if (template) setSelectedId(template.id)
	}

	const handleImportCsv = (e: ChangeEvent<HTMLInputElement>) => {
		const file = e.target.files?.[0]
		e.target.value = ''
		if (file) void generation.importCsv(file)
	}

	if (templatesLoading) return <Fallback />

	return (
		<Stack spacing={2} sx={{ pb: 2 }}>
			<Typography variant='h5' sx={{ fontWeight: 600 }}>
				Генератор подписей
			</Typography>

			{templatesError ? (
				<Paper variant='outlined' sx={{ p: 3 }}>
					<Stack spacing={1.5} sx={{ alignItems: 'flex-start' }}>
						<Typography color='error'>Не удалось загрузить шаблоны.</Typography>
						<Button
							variant='outlined'
							onClick={() => refetch()}
							startIcon={<RefreshCwIcon sx={{ fontSize: 18 }} />}
						>
							Повторить
						</Button>
					</Stack>
				</Paper>
			) : templates.length === 0 ? (
				<Paper variant='outlined' sx={{ p: 4 }}>
					<Stack spacing={1.5} sx={{ alignItems: 'flex-start' }}>
						<Typography sx={{ fontWeight: 600 }}>Нет активных шаблонов</Typography>
						<Typography variant='body2' color='text.secondary'>
							Сначала создайте и активируйте шаблон в конструкторе — генератор строит таблицу по полям,
							реально используемым в нём.
						</Typography>
						<Button variant='contained' href={AppRoutes.Templates}>
							К шаблонам
						</Button>
					</Stack>
				</Paper>
			) : selected ? (
				<>
					<Header
						template={selected}
						onTemplateChange={handleSelectTemplate}
						onImport={handleImportCsv}
						busy={generation.busy}
					/>

					<Stack direction='row' spacing={2} sx={{ alignItems: 'flex-start', flexWrap: 'wrap' }}>
						<GeneratorGrid
							key={selected.id}
							templateId={selected.id}
							rows={rows}
							onRowsChange={setRows}
							onActiveRowChange={setPreviewRowIndex}
							generation={generation}
						/>
						<Preview
							templateId={selected.id}
							values={previewValues}
							rowIndex={previewRowIndex}
							rowCount={rows.length}
						/>
					</Stack>

					<GenerationResult result={result} />
				</>
			) : null}
		</Stack>
	)
}
