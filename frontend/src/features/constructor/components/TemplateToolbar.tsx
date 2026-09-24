import { useState } from 'react'
import { Alert, AlertTitle, Button, Stack, TextField, Tooltip } from '@mui/material'
import SaveIcon from '@mui/icons-material/Save'
import DownloadIcon from '@mui/icons-material/Download'
import { useNavigate } from 'react-router'

import { useAppDispatch, useAppSelector } from '@/hooks/redux'
import { getConstructorState, markSaved, renameTemplate, resetConstructor, setDescription, setTemplate } from '../constructorSlice'
import {
	useCreateTemplateMutation,
	useDownloadSignatureMutation,
	useUpdateTemplateMutation,
} from '../api/templateApiSlice'
import { serializeStructure, serializeVariables } from '../utils/serialize'
import { AppRoutes } from '@/pages/router/routes'

export const TemplateToolbar = () => {
	const dispatch = useAppDispatch()
	const navigate = useNavigate()
	const { templateId, name, description, blocks, isDirty } = useAppSelector(getConstructorState)

	const [createTemplate] = useCreateTemplateMutation()
	const [updateTemplate] = useUpdateTemplateMutation()
	const [download] = useDownloadSignatureMutation()
	const [error, setError] = useState('')
	const [saving, setSaving] = useState(false)

	const saveHandler = async () => {
		setError('')
		const structure = serializeStructure(blocks)
		const payload = {
			name: name || 'Без названия',
			description,
			blocks: structure,
			variables: serializeVariables(blocks),
		}
		setSaving(true)
		try {
			if (templateId) {
				await updateTemplate({ id: templateId, ...payload }).unwrap()
			} else {
				const res = await createTemplate(payload).unwrap()
				dispatch(setTemplate({ id: Number(res.id), name: payload.name, description, blocks: structure }))
			}
			dispatch(markSaved())
		} catch {
			setError('Не удалось сохранить шаблон')
		} finally {
			setSaving(false)
		}
	}

	const downloadHandler = async () => {
		if (!blocks.length) return
		await download({ structure: serializeStructure(blocks), fileName: `${name || 'Подпись'}.html` })
	}

	return (
		<Stack direction={'row'} spacing={2} alignItems={'center'} flexWrap={'wrap'}>
			<TextField
				size='small'
				label='Название шаблона'
				value={name}
				onChange={e => dispatch(renameTemplate(e.target.value))}
				sx={{ minWidth: 220 }}
			/>
			<TextField
				size='small'
				label='Описание'
				value={description}
				onChange={e => dispatch(setDescription(e.target.value))}
				sx={{ minWidth: 220 }}
			/>
			<Button
				variant='outlined'
				startIcon={<SaveIcon />}
				onClick={saveHandler}
				disabled={saving || (!templateId && !blocks.length)}
				color={isDirty ? 'primary' : 'inherit'}
			>
				Сохранить
			</Button>
			<Tooltip title={blocks.length ? 'Скачать HTML подпись' : 'Сначала добавьте блоки'}>
				<span>
					<Button variant='contained' startIcon={<DownloadIcon />} onClick={downloadHandler} disabled={!blocks.length}>
						Скачать HTML
					</Button>
				</span>
			</Tooltip>
			<Button
				variant='text'
				onClick={() => {
					dispatch(resetConstructor())
					navigate(AppRoutes.Dashboard)
				}}
			>
				Мои шаблоны
			</Button>
			{error && (
				<Alert severity='error'>
					<AlertTitle>Ошибка</AlertTitle>
					{error}
				</Alert>
			)}
		</Stack>
	)
}