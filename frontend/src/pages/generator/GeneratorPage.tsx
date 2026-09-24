import { useEffect, useMemo, useState } from 'react'
import { Autocomplete, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material'
import DownloadIcon from '@mui/icons-material/Download'
import LibraryAddIcon from '@mui/icons-material/LibraryAdd'
import { useNavigate } from 'react-router'

import { useAppSelector } from '@/hooks/redux'
import { getConstructorState } from '@/features/constructor/constructorSlice'
import {
	useDownloadSignatureMutation,
	useGetTemplateByIdQuery,
	useGetTemplatesQuery,
	useRenderTemplateByIdMutation,
} from '@/features/constructor/api/templateApiSlice'
import { FieldRenderer } from '@/features/constructor/components/fields/FieldRenderer'
import { useDebounce } from '@/hooks/useDebounce'
import type { EditorField, TemplateVariable } from '@/features/constructor/types/block'
import { AppRoutes } from '@/pages/router/routes'

function toEditorField(v: TemplateVariable): EditorField {
	let type = v.type
	if (type === 'boolean') type = 'checkbox'
	if (type === 'email' || type === 'phone' || type === 'url') type = 'text'
	return { key: v.key, label: v.label, type: type as EditorField['type'] }
}

function defaultFor(v: TemplateVariable): unknown {
	if (v.default !== undefined) return v.default
	switch (v.type) {
		case 'boolean':
			return false
		case 'number':
			return 0
		case 'links':
			return []
		default:
			return ''
	}
}

export const GeneratorPage = () => {
	const navigate = useNavigate()
	const { templateId: draftTemplateId, blocks } = useAppSelector(getConstructorState)
	const { data: templates } = useGetTemplatesQuery()
	const templateList = templates?.data ?? []

	const [templateId, setTemplateId] = useState<number | null>(draftTemplateId ?? null)
	const { data: templateData } = useGetTemplateByIdQuery(templateId as number, { skip: !templateId })

	const schema = useMemo(() => templateData?.data?.variables ?? [], [templateData])
	const variables = useMemo(() => schema.map(v => toEditorField(v)), [schema])

	const [values, setValues] = useState<Record<string, unknown>>({})
	useEffect(() => {
		const init: Record<string, unknown> = {}
		for (const v of schema) init[v.key] = defaultFor(v)
		// значения из черновика конструктора, если он выбран как шаблон
		if (templateId === draftTemplateId && blocks.length) {
			for (const b of blocks) {
				for (const [k, val] of Object.entries(b.variables)) {
					if (val !== '' && val !== null) init[k] = val
				}
			}
		}
		setValues(init)
	}, [schema, templateId, draftTemplateId, blocks])

	const [render, { isLoading }] = useRenderTemplateByIdMutation()
	const [download] = useDownloadSignatureMutation()
	const [html, setHtml] = useState('')

	const stableValues = useDebounce(values, 300) as Record<string, unknown>

	useEffect(() => {
		if (!templateId) {
			setHtml('')
			return
		}
		let cancelled = false
		render({ id: templateId, values: stableValues }).then(res => {
			if (!cancelled && res.data) setHtml(res.data as string)
		})
		return () => {
			cancelled = true
		}
	}, [templateId, stableValues, render])

	const updateValue = (key: string, value: unknown) => {
		setValues(prev => ({ ...prev, [key]: value }))
	}

	return (
		<Box p={3} bgcolor='#F8F9FA' minHeight='100%'>
			<Paper sx={{ p: 3, borderRadius: 2, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
				<Stack direction={'row'} justifyContent={'space-between'} alignItems={'center'} mb={2}>
					<Typography variant='h5' fontWeight={700}>
						Генератор подписи
					</Typography>
					<Button
						variant='text'
						startIcon={<LibraryAddIcon />}
						onClick={() => navigate(AppRoutes.Constructor)}
					>
						Собрать шаблон в редакторе
					</Button>
				</Stack>

				{templateList.length === 0 && (
					<Typography color='text.secondary'>
						Шаблонов пока нет — создайте его в редакторе.
					</Typography>
				)}

				{templateList.length > 0 && (
					<>
						<Autocomplete
							options={templateList}
							getOptionLabel={t => t.name}
							value={templateList.find(t => t.id === templateId) ?? null}
							onChange={(_, v) => setTemplateId(v?.id ?? null)}
							renderInput={params => <TextField {...params} label='Шаблон подписи' />}
							fullWidth
							sx={{ mb: 3, maxWidth: 480 }}
						/>

						{templateId && (
							<Stack direction={{ xs: 'column', md: 'row' }} spacing={3} alignItems={'flex-start'}>
								<Paper variant='outlined' sx={{ p: 2, flexShrink: 0, width: { md: 360 } }}>
									<Typography variant='subtitle2' mb={1} color='text.secondary'>
										Данные подписи
									</Typography>
									<Stack spacing={2}>
										{variables.map(field => (
											<div key={field.key}>
												<FieldRenderer
													field={field}
													value={values[field.key]}
													onChange={v => updateValue(field.key, v)}
												/>
											</div>
										))}
										<Button
											variant='contained'
											startIcon={<DownloadIcon />}
											disabled={!templateId}
											onClick={() => download({ templateId: templateId as number, values, fileName: 'Подпись.html' })}
										>
											Скачать HTML
										</Button>
									</Stack>
								</Paper>

								<Box flexGrow={1} minHeight={400} position={'relative'}>
									{isLoading && <Typography variant='caption' color='text.secondary'>Обновление…</Typography>}
									{html ? (
										<iframe
											title='Предпросмотр'
											style={{ width: '100%', height: 500, border: '1px solid #e0e0e0', borderRadius: 8, background: '#fff' }}
											srcDoc={html}
										/>
									) : (
										<Typography color='text.disabled' mt={2}>
											Предпросмотр появится после выбора шаблона
										</Typography>
									)}
								</Box>
							</Stack>
						)}
					</>
				)}
			</Paper>
		</Box>
	)
}

export default GeneratorPage