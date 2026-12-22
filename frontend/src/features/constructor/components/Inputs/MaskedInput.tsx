import type { CSSProperties, FC } from 'react'
import { IMaskInput } from 'react-imask'

interface Props {
	value: string
	mask: string
	placeholder?: string
	ariaLabel?: string
	style?: CSSProperties
	onChange: (value: string) => void
}

// Поле с IMask-маской (паттерн вида +7 (000) 000-00-00): пользователь
// вводит только цифры, форматирование и курсор ведёт библиотека,
// наружу отдаётся уже отформатированная строка.
export const MaskedInput: FC<Props> = ({ value, mask, placeholder, ariaLabel, style, onChange }) => (
	<IMaskInput
		mask={mask}
		value={value}
		placeholder={placeholder}
		aria-label={ariaLabel}
		onAccept={next => onChange(String(next ?? ''))}
		style={{
			width: '100%',
			border: 0,
			outline: 0,
			background: 'transparent',
			font: 'inherit',
			fontSize: '0.875rem',
			padding: 0,
			color: 'inherit',
			...style,
		}}
	/>
)
