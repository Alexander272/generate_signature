import { useCallback, useMemo, useState, type FC } from 'react'
import { Box, Button, Paper, Stack, TextField, Typography } from '@mui/material'
import { DataSheetGrid, intColumn, keyColumn, textColumn } from 'react-datasheet-grid'
import 'react-datasheet-grid/dist/style.css'

import { Fallback } from '@/components/Fallback/Fallback'
import { AddRow } from '@/components/DataSheet/AddRow'
import { ContextMenu } from '@/components/DataSheet/ContextMenu'
import { switchColumn } from '@/components/DataSheet/switchColumn'
import { useGetTemplateFieldsQuery } from '../api/generatorApiSlice'
import type { useGeneration } from '../hooks/useGeneration'
import type { GridRow } from '../types'
import { cleanValues, fieldColumnKind, hasValues, initialValues, isAutoFilled, sortFieldsForGrid } from '../utils/values'

// Типы колонок библиотеки привязаны к типу значения ячейки (text/int/bool),
// а keyColumn стирает его до объединённого типа значения строки грида —
// приводим тип на этой границе явно, рантайм-типы не страдают.
const fieldColumn = (key: string, column: object) => keyColumn<GridRow, string>(key, column as never)

type Props = {
	/** Шаблон: поля для колонок грид запрашивает сам по id. */
	templateId: string
	/** Строками владеет страница (превью и генерация читают те же данные). */
	rows: GridRow[]
	onRowsChange: (rows: GridRow[]) => void
	onActiveRowChange: (index: number) => void
	/** Действия и флаги генерации с страницы (хук один на всё, включая импорт CSV в Header). */
	generation: ReturnType<typeof useGeneration>
}

/**
 * Таблица данных генератора: колонки — только используемые полем шаблона
 * поля (fields с бэка), каждая строка — одна подпись. Новые строки
 * создаются с дефолтами полей (общие company-значения уже подставлены).
 * Шаблон без полей — статичная подпись: таблица не нужна, только ключ.
 */
export const GeneratorGrid: FC<Props> = ({ templateId, rows, onRowsChange, onActiveRowChange, generation }) => {
	const { busy, generatingBatch, generatingOne, generateBatch, generateStatic } = generation

	// Колонки — только поля, реально используемые в шаблоне (fields с бэка,
	// не availableFields каталога редактора), с дефолтами из шаблона.
	const { data: fieldsData, isLoading: fieldsLoading, isError: fieldsError } = useGetTemplateFieldsQuery(templateId)
	const fields = fieldsData?.data.fields ?? []
	// Внутреннее состояние компонента: ключ статичного шаблона нужен
	// только этой ветке ниже, странице он не нужен.
	const [manualKey, setManualKey] = useState('')

	// Сколько непустых строк уйдёт в генерацию — считается из тех же rows.
	const cleanedCount = useMemo(() => rows.map(row => cleanValues(row)).filter(hasValues).length, [rows])

	const createRow = useCallback((): GridRow => initialValues(fields), [fields])
	// Колонки в порядке для ввода: сотрудник → свои поля → компания.
	const orderedFields = useMemo(() => sortFieldsForGrid(fields), [fields])
	const hasAutoFilled = useMemo(() => fields.some(isAutoFilled), [fields])
	// Колонка по типу поля: bool — переключатель, добавочный номер — целое,
	// остальное — текст. Типы колонок библиотеки не совпадают с объединённым
	// типом значения строки, поэтому параметризацию keyColumn приводим явно.
	const columns = useMemo(
		() =>
			orderedFields.map(field => {
				const kind = fieldColumnKind(field)
				const autoFilled = isAutoFilled(field)
				const layout = {
					title: field.label,
					basis: kind === 'bool' ? 100 : 180,
					grow: 1,
					shrink: 1,
					minWidth: kind === 'bool' ? 80 : 120,
					// Общие значения шаблона и дефолты полей уже стоят в новой
					// строке — такие колонки подсвечиваем, чтобы их не искали.
					headerClassName: autoFilled ? 'grid-autofilled' : undefined,
					cellClassName: autoFilled ? 'grid-autofilled' : undefined,
				}
				if (kind === 'bool') return fieldColumn(field.key, { ...switchColumn, ...layout })
				if (kind === 'int') return fieldColumn(field.key, { ...intColumn, ...layout })
				return fieldColumn(field.key, { ...textColumn, ...layout })
			}),
		[orderedFields],
	)

	return (
		<Paper variant='outlined' sx={{ p: 2, flex: '1 1 620px', minWidth: 340 }}>
			<Stack spacing={2}>
				<Stack
					direction='row'
					spacing={2}
					sx={{ alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap' }}
				>
					<Stack spacing={0.5}>
						<Typography variant='subtitle1' sx={{ fontWeight: 600 }}>
							Данные сотрудников
						</Typography>
						<Typography variant='body2' color='text.secondary'>
							Каждая строка — одна подпись. Колонки — только поля, используемые в шаблоне
							{fields.length > 0 ? ` (${fields.length})` : ''}; общие значения уже подставлены в новые
							строки.{hasAutoFilled ? ' Серые колонки заполняются автоматически.' : ''}
						</Typography>
					</Stack>

					<Button
						variant='outlined'
						onClick={() => void generateBatch()}
						disabled={busy || cleanedCount === 0}
					>
						{generatingBatch ? 'Генерация…' : `Сгенерировать подписи (${cleanedCount})`}
					</Button>
				</Stack>

				{fieldsLoading ? (
					<Fallback />
				) : fieldsError ? (
					<Typography color='error'>Не удалось загрузить поля шаблона — генератор недоступен.</Typography>
				) : fields.length === 0 ? (
					<Stack spacing={1.5} sx={{ alignItems: 'flex-start' }}>
						<Typography variant='body2' color='text.secondary'>
							В этом шаблоне нет полей, зависящих от сотрудника: все блоки заполнены текстом вручную (нет
							привязок вида {'{{name}}'}). Подпись получится одинаковой для всех — отдельной таблицы не
							нужно, достаточно ключа файла.
						</Typography>
						<TextField
							size='small'
							label='Ключ файла'
							value={manualKey}
							onChange={e => setManualKey(e.target.value)}
							sx={{ minWidth: 260 }}
						/>
						<Button
							variant='contained'
							onClick={() => void generateStatic(manualKey)}
							disabled={busy || !manualKey.trim()}
						>
							{generatingOne ? 'Генерация…' : 'Сгенерировать одну подпись'}
						</Button>
					</Stack>
				) : (
					<>
						<Box sx={{ '& .grid-autofilled': { backgroundColor: 'action.hover' } }}>
							<DataSheetGrid<GridRow>
								value={rows}
								onChange={onRowsChange}
								columns={columns}
								createRow={createRow}
								addRowsComponent={props => <AddRow {...props} />}
								contextMenuComponent={props => <ContextMenu {...props} />}
								onActiveCellChange={({ cell }) => {
									if (cell) onActiveRowChange(cell.row)
								}}
								height={540}
							/>
						</Box>
					</>
				)}
			</Stack>
		</Paper>
	)
}
