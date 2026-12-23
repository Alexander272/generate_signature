import { useEffect, useRef, useState } from 'react'

import type { IFetchError } from '@/app/types/error'
import { useDebounce } from './useDebounce'

const errorMessage = (err: unknown, fallback: string): string => {
	const fetchError = err as IFetchError
	return fetchError?.data?.message ?? fallback
}

type Options = {
	/** Пауза после последнего изменения входа, мс (по умолчанию 700). */
	debounceMs?: number
	/** Сообщение при ошибке рендера, если бэк не прислал своё. */
	errorText?: string
}

/**
 * Живое превью подписи: дебаунсит вход рендера (объект целиком — блоки
 * конструктора или {templateId, values} генератора) и запрашивает HTML
 * один раз на паузу в вводе, а не на каждое нажатие. Отменённые (устаревшие)
 * ответы не применяются. input = null — превью пусто.
 *
 * Начальное значение хука отдаётся сразу, без задержки дебаунса.
 */
export function useSignaturePreview<Input>(
	input: Input | null,
	render: (input: Input) => Promise<string>,
	options?: Options,
) {
	const [html, setHtml] = useState('')
	const [error, setError] = useState<string | null>(null)
	const [loading, setLoading] = useState(false)

	// render кладём в ref: inline-стрелка вызывающего пересоздаётся на
	// каждом рендере и не должна перезапускать эффект.
	const renderRef = useRef(render)
	useEffect(() => {
		renderRef.current = render
	})

	const debouncedInput = useDebounce<Input | null>(input, options?.debounceMs ?? 700)

	useEffect(() => {
		if (!debouncedInput) {
			setHtml('')
			setError(null)
			setLoading(false)
			return
		}
		let cancelled = false
		// loading — только на реально ушедший запрос: во время дебаунса
		// индикатор не мигает на каждое нажатие.
		setLoading(true)
		renderRef
			.current(debouncedInput)
			.then(next => {
				if (!cancelled) {
					setHtml(next)
					setError(null)
				}
			})
			.catch((err: unknown) => {
				if (!cancelled)
					setError(errorMessage(err, options?.errorText ?? 'Не удалось сформировать предпросмотр'))
			})
			.finally(() => {
				if (!cancelled) setLoading(false)
			})
		return () => {
			cancelled = true
		}
		// options намеренно не в deps: предпросмотр перезапускается от входа,
		// а не от смены текста ошибки/задержки.
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [debouncedInput])

	return { html, error, loading }
}
