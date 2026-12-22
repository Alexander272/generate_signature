import { useEffect, useState, type FC } from 'react'
import { Button, Typography } from '@mui/material'
import { toast } from 'react-toastify'

import { Dialog } from '@/components/Dialogs/Dialog'
import type { IFetchError } from '@/app/types/error'
import { useDialog } from '@/features/dialog/useDialog'
import { useRenderTemplateMutation } from '@/features/templates/api/templateApiSlice'
import { buildPreviewDocument, PREVIEW_IFRAME_SANDBOX } from '../utils/previewDocument'

// Демо-значения для предпросмотра: заполняют типовые персональные поля,
// лишние ключи шаблон просто игнорирует. Company-полей здесь намеренно нет:
// их значения покажет шаблон из своих общих defaultValues (подмешиваются
// бэком под значения запроса), а не заглушка.
const DEMO_VALUES: Record<string, unknown> = {
	name: 'Иван Иванов',
	position: 'Должность',
	email: 'demo@company.ru',
	phone: '+7 (___) ___-__-__',
}

// Модалка предпросмотра шаблона (вариант 'templatePreview' в dialogSlice):
// открывается useDialog('templatePreview').open({ id, title }) и сама
// рендерит HTML по id при открытии.
export const TemplatePreviewDialog: FC = () => {
	const { isOpen, context, close } = useDialog('templatePreview')
	const [renderTemplate] = useRenderTemplateMutation()
	const [html, setHtml] = useState('')

	useEffect(() => {
		if (!isOpen || !context) return
		let cancelled = false
		setHtml('')
		renderTemplate({ id: context.id, values: DEMO_VALUES })
			.unwrap()
			.then(loaded => {
				if (!cancelled) setHtml(loaded)
			})
			.catch((err: unknown) => {
				if (cancelled) return
				const fetchError = err as IFetchError
				toast.error(fetchError?.data?.message ?? 'Не удалось сформировать предпросмотр')
				close()
			})
		return () => {
			cancelled = true
		}
	}, [isOpen, context, renderTemplate, close])

	return (
		<Dialog
			open={isOpen}
			onClose={close}
			title={context?.title ?? ''}
			maxWidth='md'
			body={
				html ? (
					<iframe
						title='Предпросмотр подписи'
						sandbox={PREVIEW_IFRAME_SANDBOX}
						srcDoc={buildPreviewDocument(html)}
						style={{ width: '100%', height: 420, border: 'none' }}
					/>
				) : (
					<Typography color='text.secondary'>Формируем предпросмотр…</Typography>
				)
			}
			actions={<Button onClick={close}>Закрыть</Button>}
		/>
	)
}
