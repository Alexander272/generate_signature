import { toast } from 'react-toastify'

import type { IFetchError } from '@/app/types/error'
import type { Template } from '@/features/templates/types/template'
import {
	useCreateSignatureDataMutation,
	useGenerateTemplateBatchMutation,
	useGenerateTemplateMutation,
	useImportTemplateCsvMutation,
} from '../api/generatorApiSlice'
import type { BatchResult } from '../types'
import { displayName } from '../utils/values'

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

type Options = {
	template: Template | null
	/** Очищенные непустые строки грида (значения по ключам полей шаблона). */
	cleanedRows: Array<Record<string, unknown>>
	/** Поле ключа файла: бэк выведет из него ключ (slug от email). */
	keyField: string
	onResult: (result: BatchResult) => void
}

/**
 * Действия генератора: пачечная генерация из строк грида, одиночная для
 * статичного шаблона и импорт CSV. Результат пачки/импорта отдаёт наверх
 * через onResult (панель результата держит страница).
 */
export function useGeneration({ template, cleanedRows, keyField, onResult }: Options) {
	const [generateTemplate, { isLoading: generatingOne }] = useGenerateTemplateMutation()
	const [generateBatch, { isLoading: generatingBatch }] = useGenerateTemplateBatchMutation()
	const [createSignatureData, { isLoading: savingRows }] = useCreateSignatureDataMutation()
	const [importCsvMutation, { isLoading: importingCsv }] = useImportTemplateCsvMutation()

	const generateBatchFromRows = async () => {
		if (!template || cleanedRows.length === 0) return

		// Строки сначала сохраняем как профили (SignatureData): генерация по
		// ids привяжет подписи к данным в реестре — их можно будет
		// перегенерировать после правок шаблона, а не только ad-hoc файл.
		const signatureDataIds: string[] = []
		let saveFailures = 0
		for (const [index, values] of cleanedRows.entries()) {
			try {
				const res = await createSignatureData({
					templateId: template.id,
					name: displayName(values, index),
					values,
				}).unwrap()
				signatureDataIds.push(res.data.id)
			} catch {
				saveFailures++
			}
		}
		if (saveFailures > 0) {
			toast.error(`Не удалось сохранить данные строк: ${saveFailures}`)
		}
		if (signatureDataIds.length === 0) return

		try {
			const res = await generateBatch({
				id: template.id,
				signatureDataIds,
				keyField,
			}).unwrap()
			onResult(res.data)
			toast.success(`Создано подписей: ${res.data.generated.length}`)
			if (res.data.failed.length > 0) {
				toast.error(`Не удалось сгенерировать строк: ${res.data.failed.length}`)
			}
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось сгенерировать подписи'))
		}
	}

	/** Статичный шаблон (полей нет): подпись одна на всех, ключ задаётся вручную. */
	const generateStatic = async (key: string) => {
		if (!template || !key.trim()) return
		try {
			const res = await generateTemplate({
				id: template.id,
				values: {},
				key: key.trim(),
			}).unwrap()
			onResult({ templateId: template.id, generated: [res.data.key], failed: [] })
			toast.success(`Подпись «${res.data.key}» создана`)
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось сгенерировать подпись'))
		}
	}

	/** Импорт CSV: бэк сам сопоставляет колонки полям шаблона, сохраняет и генерирует. */
	const importCsv = async (file: File) => {
		if (!template) return
		try {
			const res = await importCsvMutation({ id: template.id, file, keyField }).unwrap()
			toast.success(`Импортировано строк: ${res.data.count}`)
			if (res.data.failed.length > 0) {
				toast.error(`Не импортировано строк: ${res.data.failed.length}`)
			}
			if (res.data.generation) onResult(res.data.generation)
		} catch (err) {
			toast.error(errorMessage(err, 'Не удалось импортировать CSV'))
		}
	}

	return {
		busy: generatingOne || generatingBatch || savingRows || importingCsv,
		generatingOne,
		generatingBatch: generatingBatch || savingRows,
		importingCsv,
		generateBatch: generateBatchFromRows,
		generateStatic,
		importCsv,
	}
}
