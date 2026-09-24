import { toast } from 'react-toastify'

import type { IFetchError } from '@/app/types/error'
import { HttpCodes } from '@/constants/httpCodes'
import { saveAs } from '@/utils/saveAs'
import { apiSlice } from '@/app/apiSlice'
import type {
	GenerationDetail,
	GenerationListItem,
	Template,
	TemplateListItem,
	TemplateVariable,
} from '../types/block'

export type RenderPayload = {
	structure?: unknown
	templateId?: number
	values?: Record<string, unknown>
}

const templateApiSlice = apiSlice.injectEndpoints({
	overrideExisting: false,
	endpoints: builder => ({
		getTemplates: builder.query<{ data: TemplateListItem[]; total?: number }, void>({
			query: () => '/templates',
			providesTags: ['Template'],
		}),
		getTemplateById: builder.query<{ data: Template }, number>({
			query: id => `/template/${id}`,
		}),
		createTemplate: builder.mutation<
			{ id: string },
			{ name: string; description: string; blocks: unknown; variables?: TemplateVariable[] }
		>({
			query: body => ({
				url: '/template',
				method: 'POST',
				body,
			}),
			invalidatesTags: ['Template'],
		}),
		updateTemplate: builder.mutation<
			void,
			{ id: number; name: string; description: string; blocks: unknown; variables?: TemplateVariable[] }
		>({
			query: ({ id, ...body }) => ({
				url: `/template/${id}`,
				method: 'PUT',
				body,
			}),
			invalidatesTags: ['Template'],
		}),
		deleteTemplate: builder.mutation<void, number>({
			query: id => ({
				url: `/template/${id}`,
				method: 'DELETE',
			}),
			invalidatesTags: ['Template'],
		}),

		renderBlocks: builder.mutation<string, RenderPayload>({
			queryFn: async (dto, _api, _extra, baseQuery) => {
				const result = await baseQuery({
					url: '/signature/render',
					cache: 'no-cache',
					method: 'POST',
					body: dto,
					responseHandler: response => (response.status === HttpCodes.OK ? response.text() : response.json()),
				})
				if (result.error) {
					const fetchError = result.error as IFetchError
					toast.error(fetchError.data?.message ?? 'Ошибка рендера', { autoClose: false })
					return { data: '' }
				}
				return { data: result.data as string }
			},
		}),
		renderTemplateById: builder.mutation<string, { id: number; values?: Record<string, unknown> }>({
			queryFn: async (dto, _api, _extra, baseQuery) => {
				const result = await baseQuery({
					url: `/template/${dto.id}/render`,
					cache: 'no-cache',
					method: 'POST',
					body: { values: dto.values ?? {} },
					responseHandler: response => (response.status === HttpCodes.OK ? response.text() : response.json()),
				})
				if (result.error) {
					const fetchError = result.error as IFetchError
					toast.error(fetchError.data?.message ?? 'Ошибка рендера', { autoClose: false })
					return { data: '' }
				}
				return { data: result.data as string }
			},
		}),
		downloadSignature: builder.mutation<void, RenderPayload & { fileName?: string }>({
			queryFn: async (dto, _api, _extra, baseQuery) => {
				const { fileName, ...body } = dto
				const result = await baseQuery({
					url: '/signature/render',
					cache: 'no-cache',
					method: 'POST',
					body,
					responseHandler: response => (response.status === HttpCodes.OK ? response.blob() : response.json()),
				})
				if (result.error) {
					const fetchError = result.error as IFetchError
					toast.error(fetchError.data?.message ?? 'Ошибка', { autoClose: false })
					return { data: undefined }
				}
				if (result.data instanceof Blob) saveAs(result.data, fileName ?? 'Подпись.html')
				return { data: undefined }
			},
		}),
		bulkFromFile: builder.mutation<void, { templateId: number; file: File; mapping?: Array<{ csvColumn: string; varKey: string }> }>({
			queryFn: async (dto, _api, _extra, baseQuery) => {
				const form = new FormData()
				form.append('file', dto.file)
				if (dto.mapping?.length) form.append('mapping', JSON.stringify(dto.mapping))
				const result = await baseQuery({
					url: `/signature/file?templateId=${dto.templateId}`,
					cache: 'no-cache',
					method: 'POST',
					body: form,
					responseHandler: response => (response.status === HttpCodes.OK ? response.blob() : response.json()),
				})
				if (result.error) {
					const fetchError = result.error as IFetchError
					toast.error(fetchError.data?.message ?? 'Не удалось обработать файл', { autoClose: false })
					return { data: undefined }
				}
				if (result.data instanceof Blob) saveAs(result.data, 'Подписи.zip')
				return { data: undefined }
			},
		}),

		getGenerations: builder.query<{ data: GenerationListItem[]; total?: number }, void>({
			query: () => '/generations',
			providesTags: ['Generation'],
		}),
		getGenerationById: builder.query<{ data: GenerationDetail }, number>({
			query: id => `/generation/${id}`,
		}),
		createGeneration: builder.mutation<
			{ id: string },
			{ templateId: number; name: string; headers: string[]; data: Record<string, unknown>[] }
		>({
			query: body => ({
				url: '/generation',
				method: 'POST',
				body,
			}),
			invalidatesTags: ['Generation'],
		}),
		deleteGeneration: builder.mutation<void, number>({
			query: id => ({
				url: `/generation/${id}`,
				method: 'DELETE',
			}),
			invalidatesTags: ['Generation'],
		}),
		renderGeneration: builder.mutation<void, number>({
			queryFn: async (id, _api, _extra, baseQuery) => {
				const result = await baseQuery({
					url: `/generation/${id}/render`,
					cache: 'no-cache',
					method: 'POST',
					responseHandler: response => (response.status === HttpCodes.OK ? response.blob() : response.json()),
				})
				if (result.error) {
					const fetchError = result.error as IFetchError
					toast.error(fetchError.data?.message ?? 'Не удалось сгенерировать подписи', { autoClose: false })
					return { data: undefined }
				}
				if (result.data instanceof Blob) saveAs(result.data, `Подписи-${id}.zip`)
				return { data: undefined }
			},
		}),
	}),
})

export const {
	useGetTemplatesQuery,
	useGetTemplateByIdQuery,
	useCreateTemplateMutation,
	useUpdateTemplateMutation,
	useDeleteTemplateMutation,
	useRenderBlocksMutation,
	useRenderTemplateByIdMutation,
	useDownloadSignatureMutation,
	useBulkFromFileMutation,
	useGetGenerationsQuery,
	useGetGenerationByIdQuery,
	useCreateGenerationMutation,
	useDeleteGenerationMutation,
	useRenderGenerationMutation,
} = templateApiSlice