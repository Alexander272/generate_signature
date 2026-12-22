import { useEffect, useState, type FC } from 'react'
import { Button, FormControlLabel, Stack, TextField, Typography } from '@mui/material'
import { toast } from 'react-toastify'

import { Dialog } from '@/components/Dialogs/Dialog'
import type { IFetchError } from '@/app/types/error'
import { useDialog } from '@/features/dialog/useDialog'
import type { TemplateFormMode } from '@/features/dialog/dialogSlice'
import { useCreateTemplateMutation, useUpdateTemplateMutation } from '@/features/templates/api/templateApiSlice'
import type { Template } from '@/features/templates/types/template'
import { Switch } from '@/components/Switch/Switch'
import { SaveIcon } from 'lucide-mui'

type Props = {
	/** Созданный/обновлённый шаблон — вызывающий при желании выбирает его текущим. */
	onSuccess?: (template: Template) => void
}

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

const DIALOG_TITLES: Record<TemplateFormMode, string> = {
	create: 'Новый шаблон',
	edit: 'Редактирование шаблона',
	duplicate: 'Дублировать шаблон',
}

const DIALOG_SUBMIT_LABELS: Record<TemplateFormMode, string> = {
	create: 'Создать',
	edit: 'Сохранить',
	duplicate: 'Дублировать',
}

// Общие значения шаблона (ключи Values): одинаково для всех сотрудников,
// поэтому заполняются один раз здесь, а не в каждой строке данных/CSV.
const DEFAULT_VALUE_FIELDS = [
	{ key: 'companyName', label: 'Название компании' },
	{ key: 'companyWebsite', label: 'Сайт компании' },
	{ key: 'companyLogoUrl', label: 'Логотип компании (URL)' },
] as const

type DefaultValueKey = (typeof DEFAULT_VALUE_FIELDS)[number]['key']

const asText = (value: unknown): string =>
	typeof value === 'string' ? value : value == null ? '' : String(value)

// Модалка шаблона (вариант 'templateForm' в dialogSlice): создание /
// редактирование / дублирование. Открывается из любого места через
// useDialog('templateForm').open({ mode, source }) и монтируется один раз
// на уровне страницы; форму, валидацию и мутации держит сама.
export const TemplateFormDialog: FC<Props> = ({ onSuccess }) => {
	const { isOpen, context, close } = useDialog('templateForm')
	const [createTemplate, { isLoading: isCreating }] = useCreateTemplateMutation()
	const [updateTemplate, { isLoading: isUpdating }] = useUpdateTemplateMutation()

	const [name, setName] = useState('')
	const [description, setDescription] = useState('')
	const [isActive, setIsActive] = useState(true)
	const [nameError, setNameError] = useState(false)
	const [defaultValues, setDefaultValues] = useState<Record<DefaultValueKey, string>>({
		companyName: '',
		companyWebsite: '',
		companyLogoUrl: '',
	})

	const mode = context?.mode ?? null
	const source = context?.source ?? null

	// Форма инициализируется от режима и шаблона-источника при открытии.
	useEffect(() => {
		if (!context) return
		setName(
			context.mode === 'create'
				? ''
				: context.mode === 'duplicate' && context.source
					? `${context.source.name} (копия)`
					: (context.source?.name ?? ''),
		)
		setDescription(context.mode === 'create' ? '' : (context.source?.description ?? ''))
		setDefaultValues({
			companyName:
				context.mode === 'create' ? '' : asText(context.source?.defaultValues?.companyName),
			companyWebsite:
				context.mode === 'create' ? '' : asText(context.source?.defaultValues?.companyWebsite),
			companyLogoUrl:
				context.mode === 'create' ? '' : asText(context.source?.defaultValues?.companyLogoUrl),
		})
		// Копию по умолчанию не активируем — включается тумблером в модалке.
		setIsActive(
			context.mode === 'create'
				? true
				: context.mode === 'duplicate'
					? false
					: (context.source?.isActive ?? true),
		)
		setNameError(false)
	}, [isOpen, context])

	// Только непустые общие значения: пустое поле в строке потом возьмётся
	// из шаблона, а пустое здесь просто не задаёт общее значение.
	const buildDefaultValues = (): Record<string, string> => {
		const out: Record<string, string> = {}
		for (const { key } of DEFAULT_VALUE_FIELDS) {
			const value = defaultValues[key].trim()
			if (value) out[key] = value
		}
		return out
	}

	const handleSubmit = async () => {
		if (!mode) return
		if (!name.trim()) {
			setNameError(true)
			return
		}
		try {
			if (mode === 'edit') {
				if (!source) return
				const res = await updateTemplate({
					id: source.id,
					name: name.trim(),
					description: description.trim(),
					blocks: source.blocks,
					defaultValues: buildDefaultValues(),
					isActive,
				}).unwrap()
				onSuccess?.(res.data)
				toast.success('Шаблон сохранён')
			} else if (mode === 'duplicate') {
				if (!source) return
				// Отдельного эндпоинта дублирования нет: создаём новый шаблон
				// с глубокой копией блоков источника (и его общих значений).
				const res = await createTemplate({
					name: name.trim(),
					description: description.trim(),
					blocks: JSON.parse(JSON.stringify(source.blocks ?? [])),
					defaultValues: buildDefaultValues(),
					isActive,
				}).unwrap()
				onSuccess?.(res.data)
				toast.success('Создана копия шаблона')
			} else {
				const res = await createTemplate({
					name: name.trim(),
					description: description.trim(),
					blocks: [],
					defaultValues: buildDefaultValues(),
					isActive,
				}).unwrap()
				onSuccess?.(res.data)
				toast.success('Шаблон создан')
			}
			close()
		} catch (err) {
			const fallback =
				mode === 'edit'
					? 'Не удалось сохранить шаблон'
					: mode === 'duplicate'
						? 'Не удалось дублировать шаблон'
						: 'Не удалось создать шаблон'
			toast.error(errorMessage(err, fallback))
		}
	}

	const pending = isCreating || isUpdating

	return (
		<Dialog
			open={isOpen && mode !== null}
			onClose={close}
			title={mode ? DIALOG_TITLES[mode] : ''}
			caption={mode === 'duplicate' && source ? `Будет создана копия шаблона «${source.name}»` : undefined}
			maxWidth='sm'
			body={
				<Stack spacing={2}>
					<TextField
						label='Название'
						required
						fullWidth
						value={name}
						error={nameError}
						helperText={nameError ? 'Название не может быть пустым' : 'Должно быть уникальным'}
						onChange={e => {
							setName(e.target.value)
							setNameError(false)
						}}
					/>
					<TextField
						label='Описание'
						fullWidth
						multiline
						minRows={2}
						value={description}
						onChange={e => setDescription(e.target.value)}
					/>
					<Stack spacing={1.5}>
						<Stack spacing={0.5}>
							<Typography variant='subtitle2'>Общие значения для всех сотрудников</Typography>
							<Typography variant='body2' color='text.secondary'>
								Подставятся в подпись, если не заполнены в строке данных или CSV. Пустые поля не
								сохраняются.
							</Typography>
						</Stack>
						{DEFAULT_VALUE_FIELDS.map(({ key, label }) => (
							<TextField
								key={key}
								label={label}
								fullWidth
								value={defaultValues[key]}
								onChange={e => setDefaultValues(prev => ({ ...prev, [key]: e.target.value }))}
							/>
						))}
					</Stack>
					<FormControlLabel
						control={
							<Switch checked={isActive} onChange={e => setIsActive(e.target.checked)} sx={{ mr: 1 }} />
						}
						label='Активный шаблон'
					/>
				</Stack>
			}
			actions={
				<Stack direction={'row'} spacing={2} sx={{ ml: 'auto' }}>
					<Button onClick={close} disabled={pending}>
						Отмена
					</Button>
					<Button variant='contained' onClick={handleSubmit} disabled={pending}>
						<SaveIcon sx={{ fontSize: 16, mr: 1 }} />{' '}
						{pending ? 'Сохранение…' : mode ? DIALOG_SUBMIT_LABELS[mode] : ''}
					</Button>
				</Stack>
			}
		/>
	)
}
