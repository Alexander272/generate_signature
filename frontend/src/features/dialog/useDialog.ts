import { useCallback } from 'react'

import { useAppDispatch, useAppSelector } from '@/hooks/redux'
import {
	changeDialogIsOpen,
	getDialogState,
	type ChangeDialogAction,
	type DialogContextMap,
	type DialogVariant,
} from './dialogSlice'

// Аргументы open(): контекст обязателен, если у варианта он не undefined
// (для blockForm корень — это open({}), а не open()).
type OpenArgs<Context> = Context extends undefined ? [] : [context: Context]

/**
 * Хук варианта модалки: чтение состояния в компоненте диалога и открытие
 * из любого места дерева.
 *
 * const templateForm = useDialog('templateForm')
 * templateForm.open({ mode: 'create' }) // тип контекста проверяется по DialogContextMap
 */
export function useDialog<K extends DialogVariant>(variant: K) {
	const dispatch = useAppDispatch()
	const dialog = useAppSelector(getDialogState(variant))

	const open = useCallback(
		(...args: OpenArgs<DialogContextMap[K]>) =>
			dispatch(
				changeDialogIsOpen({
					variant,
					isOpen: true,
					context: args[0],
				} as ChangeDialogAction),
			),
		[dispatch, variant],
	)

	const close = useCallback(
		() => dispatch(changeDialogIsOpen({ variant, isOpen: false } as ChangeDialogAction)),
		[dispatch, variant],
	)

	return {
		isOpen: dialog?.isOpen ?? false,
		context: dialog?.context,
		open: open as (...args: OpenArgs<DialogContextMap[K]>) => void,
		close,
	}
}
