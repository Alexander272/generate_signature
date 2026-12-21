import type { FetchBaseQueryError } from '@reduxjs/toolkit/query'

import { apiSlice } from '@/app/apiSlice'
import { HttpCodes } from '@/constants/httpCodes'
import type { Template, TemplateInput } from '../types/template'

const templateApiSlice = apiSlice.injectEndpoints({
	overrideExisting: false,
	endpoints: builder => ({
		getTemplates: builder.query<{ data: Template[]; total?: number }, { activeOnly?: boolean }>({
			query: ({ activeOnly }) => `/v1/templates${activeOnly ? '?activeOnly=true' : ''}`,
			providesTags: ['Template'],
		}),
		getTemplateById: builder.query<{ data: Template }, string>({
			query: id => `/v1/templates/${id}`,
			providesTags: ['Template'],
		}),
		createTemplate: builder.mutation<{ data: Template }, TemplateInput>({
			query: body => ({
				url: '/v1/templates',
				method: 'POST',
				body,
			}),
			invalidatesTags: ['Template'],
		}),
		updateTemplate: builder.mutation<
			{ data: Template },
			{ id: string } & TemplateInput
		>({
			query: ({ id, ...body }) => ({
				url: `/v1/templates/${id}`,
				method: 'PUT',
				body,
			}),
			invalidatesTags: ['Template'],
		}),
		deleteTemplate: builder.mutation<{ data: { status: string } }, string>({
			query: id => ({
				url: `/v1/templates/${id}`,
				method: 'DELETE',
			}),
			invalidatesTags: ['Template'],
		}),
		// Рендер HTML текстом, не JSON: queryFn с responseHandler.
		// Ошибки не тостим здесь — показ сообщения на стороне вызывающего.
		renderTemplate: builder.mutation<
			string,
			{ id: string; values?: Record<string, unknown> }
		>({
			queryFn: async (dto, _api, _extra, baseQuery) => {
				const result = await baseQuery({
					url: `/v1/templates/${dto.id}/render`,
					method: 'POST',
					body: { values: dto.values ?? {} },
					responseHandler: response =>
						response.status === HttpCodes.OK ? response.text() : response.json(),
				})
				if (result.error) return { error: result.error as FetchBaseQueryError }
				return { data: result.data as string }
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
	useRenderTemplateMutation,
} = templateApiSlice
