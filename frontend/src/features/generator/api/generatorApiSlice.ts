import { apiSlice } from '@/app/apiSlice'
import type { BatchResult, CsvImportResponse, SignatureData, TemplateFieldsResponse } from '../types'

const generatorApiSlice = apiSlice.injectEndpoints({
	overrideExisting: false,
	endpoints: builder => ({
		// Поля шаблона: fields — только реально привязанные в blocks поля
		// (форма генератора строится по ним), с дефолтами из шаблона.
		getTemplateFields: builder.query<{ data: TemplateFieldsResponse }, string>({
			query: id => `/v1/templates/${id}/fields`,
		}),
		// Генерация одной подписи по явному ключу файла.
		generateTemplate: builder.mutation<
			{ data: { key: string } },
			{ id: string; values: Record<string, unknown>; key: string }
		>({
			query: ({ id, values, key }) => ({
				url: `/v1/templates/${id}/generate`,
				method: 'POST',
				body: { values, key },
			}),
		}),
		// Сохранить набор значений строки как профиль (SignatureData):
		// генерация по ids привязывается к профилям в реестре — работает
		// перегенерация после правок шаблона.
		createSignatureData: builder.mutation<
			{ data: SignatureData },
			{ templateId?: string; name: string; values: Record<string, unknown> }
		>({
			query: body => ({
				url: '/v1/signature-data',
				method: 'POST',
				body,
			}),
		}),
		// Пачка: по сохранённым profiles (signatureDataIds) или ad-hoc строкам;
		// ключ выводит бэк из keyField (slug от email).
		generateTemplateBatch: builder.mutation<
			{ data: BatchResult },
			{
				id: string
				signatureDataIds?: string[]
				rows?: Array<{ values: Record<string, unknown> }>
				keyField?: string
			}
		>({
			query: ({ id, signatureDataIds, rows, keyField }) => ({
				url: `/v1/templates/${id}/generate-batch`,
				method: 'POST',
				body: {
					signatureDataIds: signatureDataIds ?? [],
					rows: rows ?? [],
					keyField: keyField ?? '',
				},
			}),
		}),
		// Импорт CSV (автомаппинг колонок по полям шаблона) с генерацией следом.
		importTemplateCsv: builder.mutation<
			{ data: CsvImportResponse },
			{ id: string; file: File; keyField?: string }
		>({
			query: ({ id, file, keyField }) => {
				const form = new FormData()
				form.append('file', file)
				form.append('generate', '1')
				if (keyField) form.append('keyField', keyField)
				return {
					url: `/v1/templates/${id}/import-csv`,
					method: 'POST',
					body: form,
				}
			},
		}),
	}),
})

export const {
	useGetTemplateFieldsQuery,
	useGenerateTemplateMutation,
	useGenerateTemplateBatchMutation,
	useCreateSignatureDataMutation,
	useImportTemplateCsvMutation,
} = generatorApiSlice
