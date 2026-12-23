import { useEffect, type FC } from 'react'
import { Button, Paper, Stack, Tooltip, Typography } from '@mui/material'
import { Edit2Icon, PlusIcon, SaveIcon } from 'lucide-mui'

import type { Template } from '@/features/templates/types/template'
import type { BrickLevel } from '@/features/templates/types/brick'
import { useDialog } from '@/features/dialog/useDialog'
import { useGetTemplatesQuery } from '@/features/templates/api/templateApiSlice'
import { TemplateSelect } from '@/features/templates/components/TemplateSelect'
import { SegmentedToggleGroup } from '@/components/SegmentedToggleGroup/SegmentedToggleGroup'
import { StatusBadge } from '@/components/StatusBadge/StatusBadge'

const segmentOptions: { value: BrickLevel; label: string }[] = [
	{ value: 'simple', label: 'Простой' },
	{ value: 'advanced', label: 'Расширенный' },
]

type Props = {
	mode: BrickLevel
	setMode: (value: BrickLevel) => void
	/** Выбранный шаблон держит страница (она же монтирует TemplateFormDialog и получает onSuccess). */
	template?: Template
	onTemplateChange: (template: Template | undefined) => void
	/** Сохранить черновик блоков в выбранный шаблон (страница владеет черновиком). */
	onSave?: () => void
	saving?: boolean
	/** Черновик отличается от сохранённого шаблона — кнопка акцентируется. */
	dirty?: boolean
}

export const Header: FC<Props> = ({ mode, setMode, template, onTemplateChange, onSave, saving, dirty }) => {
	const { data: templates } = useGetTemplatesQuery({})

	// Модалка шаблона — глобальный вариант 'templateForm' (features/dialog):
	// открывается отсюда, рендерится один раз на странице конструктора.
	const templateForm = useDialog('templateForm')

	useEffect(() => {
		if (!template && templates?.data?.length) {
			onTemplateChange(templates.data[0])
		}
	}, [template, templates, onTemplateChange])

	const openCreate = () => templateForm.open({ mode: 'create' })
	const openEdit = () => template && templateForm.open({ mode: 'edit', source: template })
	const openDuplicate = (source: Template) => templateForm.open({ mode: 'duplicate', source })

	return (
		<Paper variant='outlined' sx={{ p: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
			<Stack>
				<Stack direction={'row'} spacing={0.5} sx={{ alignItems: 'center', mb: 0.5 }}>
					{templates && template ? (
						<TemplateSelect
							options={templates.data || []}
							value={template}
							onChange={onTemplateChange}
							onNew={openCreate}
							onDuplicate={openDuplicate}
						/>
					) : templates ? (
						// Шаблонов ещё нет — TemplateSelect рендерить нечего, создание доступно кнопкой.
						<Button variant='outlined' startIcon={<PlusIcon sx={{ fontSize: 16 }} />} onClick={openCreate}>
							Новый шаблон
						</Button>
					) : null}

					<StatusBadge active={template?.isActive || false} label={template?.isActive ? 'Активен' : 'Выкл'} />

					<Tooltip title='Редактировать шаблон'>
						<span>
							<Button color='inherit' sx={{ minWidth: 36 }} disabled={!template} onClick={openEdit}>
								<Edit2Icon sx={{ fontSize: 16 }} />
							</Button>
						</span>
					</Tooltip>
				</Stack>

				<Typography variant='body2' sx={{ px: 1.5, color: '#6b7280', display: { xs: 'none', sm: 'block' } }}>
					{template?.description}
				</Typography>
			</Stack>

			<Stack direction={'row'} spacing={2} sx={{ height: 40 }}>
				<SegmentedToggleGroup value={mode} onChange={setMode} options={segmentOptions} />

				<Stack>
					<Tooltip
						title={
							!template
								? 'Сначала создайте шаблон'
								: dirty
									? 'Сохранить правки блоков (Ctrl+S)'
									: 'Нет несохранённых правок'
						}
					>
						<span>
							<Button
								variant={'outlined'}
								sx={{ height: 40 }}
								disabled={!template || !dirty || saving}
								onClick={onSave}
							>
								<SaveIcon sx={{ fontSize: 16, mr: 1 }} /> {saving ? 'Сохранение…' : 'Сохранить'}
							</Button>
						</span>
					</Tooltip>
				</Stack>
			</Stack>
		</Paper>
	)
}
