import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

import type { RootState } from '@/app/store'
import type { Template } from '@/features/templates/types/template'

// Глобальный реестр модалок: variant -> контекст открытия.
// Новая модалка = одна запись в DialogContextMap (тип контекста, без
// `unknown` и кастов у потребителей) + компонент, читающий свой вариант
// через useDialog и смонтированный на уровне страницы. Открыть модалку
// может любой компонент через useDialog(variant).open(context).
//
// Контекст обязан быть сериализуемым JSON (данные, не колбэки): функции
// и не-сериализуемые объекты сюда класть нельзя, результат диалога
// возвращается не через контекст, а через onSuccess компонента или
// инвалидацию RTK Query.

export type TemplateFormMode = 'create' | 'edit' | 'duplicate'

export interface TemplateFormContext {
	mode: TemplateFormMode
	/** Шаблон-источник для edit/duplicate; для create не нужен. */
	source?: Template
}

export interface TemplatePreviewContext {
	id: string
	title: string
}

export interface BlockFormContext {
	/** Куда добавлять: родитель-контейнер (twoColumns) по instanceId; undefined — в корень. */
	parentInstanceId?: string
	/** Колонка родителя (0-based), если задан parentInstanceId. */
	columnIndex?: number
}

export interface DialogContextMap {
	templateForm: TemplateFormContext
	templatePreview: TemplatePreviewContext
	blockForm: BlockFormContext
}

export type DialogVariant = keyof DialogContextMap

export interface DialogOptions<Context> {
	isOpen: boolean
	context?: Context
}

export type DialogState = {
	[K in DialogVariant]?: DialogOptions<DialogContextMap[K]>
}

// Дискриминированный union экшенов: variant определяет тип context.
// dispatch({variant: 'templateForm', isOpen: true, context: {...}})
// проверяется компилятором до каждого варианта отдельно.
export type ChangeDialogAction = {
	[K in DialogVariant]: {
		variant: K
		isOpen: boolean
		context?: DialogContextMap[K]
	}
}[DialogVariant]

const initialState: DialogState = {}

const dialogSlice = createSlice({
	name: 'dialog',
	initialState,
	reducers: {
		changeDialogIsOpen: (state, action: PayloadAction<ChangeDialogAction>) => {
			const { variant, isOpen, context } = action.payload
			// Закрытие без context затирает его в undefined — стейл-контекст
			// не переживает закрытие и не подмешивается при следующем открытии.
			// Через Record: запись mapped-стейта по union-variant упирается в
			// пересечение контекстов всех вариантов; соответствие variant<->context
			// уже проверено типом экшена на dispatch-е.
			;(state as Record<DialogVariant, DialogOptions<unknown>>)[variant] = { isOpen, context }
		},

		resetDialog: () => initialState,
	},
})

export const getDialogState =
	<K extends DialogVariant>(variant: K) =>
	(state: RootState): DialogOptions<DialogContextMap[K]> | undefined =>
		state.dialog[variant]

export const dialogPath = dialogSlice.name
export const dialogReducer = dialogSlice.reducer

export const { changeDialogIsOpen, resetDialog } = dialogSlice.actions
