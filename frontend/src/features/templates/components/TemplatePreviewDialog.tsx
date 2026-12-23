import { useEffect, useMemo, type FC } from 'react'
import { Button } from '@mui/material'
import { toast } from 'react-toastify'

import { Dialog } from '@/components/Dialogs/Dialog'
import { SignatureFrame } from '@/components/SignaturePreview/SignatureFrame'
import { useSignaturePreview } from '@/hooks/useSignaturePreview'
import { useDialog } from '@/features/dialog/useDialog'
import { useRenderTemplateMutation } from '@/features/templates/api/templateApiSlice'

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

	const input = useMemo(
		() => (isOpen && context ? { id: context.id, values: DEMO_VALUES } : null),
		[isOpen, context],
	)
	const { html, error } = useSignaturePreview(
		input,
		current => renderTemplate({ id: current.id, values: current.values }).unwrap(),
		{ debounceMs: 0 },
	)

	// Ошибка рендера в модалке — тост + закрытие (как было до общего хука).
	useEffect(() => {
		if (error) {
			toast.error(error)
			close()
		}
	}, [error, close])

	return (
		<Dialog
			open={isOpen}
			onClose={close}
			title={context?.title ?? ''}
			maxWidth='md'
			body={
				<SignatureFrame
					html={html}
					bordered={false}
					height={420}
					emptyText='Формируем предпросмотр…'
				/>
			}
			actions={<Button onClick={close}>Закрыть</Button>}
		/>
	)
}
