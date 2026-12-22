import { Fragment, useMemo, useState, type FC, type ReactNode } from 'react'
import { Box, InputBase, Typography } from '@mui/material'

import type { FieldSpec, ParamSpec } from '@/features/templates/types/brick'
import { MaskedInput } from './MaskedInput'
import { exactFieldKey, FieldRefTextField } from './FieldRefTextField'
import { assembleTemplate, parseTemplate, parseTemplateValue, type TemplateNode } from '../../utils/segmentedTemplate'
import { FieldRefMaskedField } from './FieldRefMaskedField'

// Общая рамка сегментных полей (стиль из проекта-accounting): одна коробка
// с несколькими инпутами внутри, клик по коробке фокусирует первое поле.
const SegmentedBox: FC<{ children: ReactNode }> = ({ children }) => (
	<Box
		onClick={e => {
			if ((e.target as HTMLElement).closest('input')) return
			e.currentTarget.querySelector('input')?.focus()
		}}
		sx={theme => ({
			display: 'flex',
			alignItems: 'center',
			height: 40,
			borderRadius: 2,
			border: '1px solid',
			borderColor: theme.palette.mode === 'light' ? 'rgba(0, 0, 0, 0.23)' : 'rgba(255, 255, 255, 0.23)',
			bgcolor: 'background.paper',
			px: 1.5,
			gap: 0.75,
			transition: theme.transitions.create(['border-color']),
			'&:hover': { borderColor: 'text.primary' },
			'&:focus-within': {
				borderColor: 'primary.main',
				boxShadow: `inset 0 0 0 1px ${theme.palette.primary.main}`,
			},
		})}
	>
		{children}
	</Box>
)

interface MaskedFieldProps {
	value: string
	mask: string
	placeholder?: string
	onChange: (value: string) => void
}

/** Одиночное поле с маской в сегментной рамке (ParamSpec.mask без template). */
export const MaskedField: FC<MaskedFieldProps> = ({ value, mask, placeholder, onChange }) => (
	<SegmentedBox>
		<MaskedInput
			value={value}
			mask={mask}
			placeholder={placeholder}
			onChange={onChange}
			style={{ flex: '1 1 0' }}
		/>
	</SegmentedBox>
)

interface SegmentedTemplateFieldProps {
	spec: ParamSpec
	value: unknown
	fields: FieldSpec[]
	onChange: (value: unknown) => void
}

// Сегментный параметр (ParamSpec.template + segments): значение собирается
// шаблоном из сегментов, каждый сегмент — отдельный инпут в общей рамке,
// литералы шаблона между ними показываются как «единицы» (напр. «@» или
// «(доб.»). Предзаполненные сегменты (default) можно править; необязательные
// части в [скобках] выпадают из сборки, пока их сегменты пустые.
// Локальное состояние сегментов разбирается из текущего значения один раз
// при монтировании (панель редактора ключевается instanceId блока).
export const SegmentedTemplateField: FC<SegmentedTemplateFieldProps> = ({ spec, value, fields, onChange }) => {
	const nodes = useMemo(() => parseTemplate(spec.template ?? ''), [spec.template])
	const defaults = useMemo(
		() => Object.fromEntries((spec.segments ?? []).map(segment => [segment.name, segment.default ?? ''])),
		[spec.segments],
	)
	const [segments, setSegments] = useState<Record<string, string>>(() =>
		parseTemplateValue(nodes, typeof value === 'string' ? value : '', defaults),
	)

	const setSegment = (name: string, segmentValue: string) => {
		const next = { ...segments, [name]: segmentValue }
		setSegments(next)
		onChange(assembleTemplate(nodes, next))
	}

	const renderSegment = (name: string): ReactNode => {
		const segmentSpec = spec.segments?.find(segment => segment.name === name)
		const segmentValue = segments[name] ?? ''
		const flex = segmentSpec?.flex ?? 1

		if (segmentSpec?.mask && segmentSpec?.allowFieldRef) {
			return (
				<Box key={name} sx={{ flex: `${flex} 1 0`, minWidth: 0 }}>
					<FieldRefMaskedField
						value={segmentValue}
						mask={segmentSpec.mask}
						placeholder={segmentSpec.placeholder}
						ariaLabel={segmentSpec.label ?? name}
						allowFieldRef
						fields={fields}
						onChange={next => setSegment(name, next)}
						sx={{
							border: 'none',
							minHeight: 28,
							px: exactFieldKey(segmentValue) ? 1 : 0,
							py: 0,
							borderRadius: 1,
							'&:focus-within': { boxShadow: 'none' },
						}}
					/>
				</Box>
			)
		}

		if (segmentSpec?.mask && !segmentSpec?.allowFieldRef) {
			return (
				<MaskedInput
					key={name}
					value={segmentValue}
					mask={segmentSpec.mask}
					placeholder={segmentSpec.placeholder}
					ariaLabel={segmentSpec.label ?? name}
					onChange={next => setSegment(name, next)}
					style={{ flex: `${flex} 1 0`, minWidth: 0 }}
				/>
			)
		}

		// Сегмент с allowFieldRef: вводится как текст с возможностью
		// вставить/заменить на {{ключ}} (точное значение — чип привязки).
		if (!segmentSpec?.mask && segmentSpec?.allowFieldRef) {
			return (
				<Box key={name} sx={{ flex: `${flex} 1 0`, minWidth: 0 }}>
					<FieldRefTextField
						value={segmentValue}
						placeholder={segmentSpec.placeholder}
						allowFieldRef
						fields={fields}
						onChange={next => setSegment(name, next)}
						sx={{
							border: 'none',
							minHeight: 28,
							px: 1,
							py: 0,
							borderRadius: 1,
							'&:focus-within': { boxShadow: 'none' },
						}}
					/>
				</Box>
			)
		}

		return (
			<InputBase
				key={name}
				value={segmentValue}
				placeholder={segmentSpec?.placeholder}
				inputProps={{ 'aria-label': segmentSpec?.label ?? name }}
				onChange={e => setSegment(name, e.target.value)}
				sx={{
					flex: `${flex} 1 0`,
					minWidth: 0,
					'& input': { p: 0, fontSize: '0.875rem' },
				}}
			/>
		)
	}

	const renderNodes = (list: TemplateNode[], path: string): ReactNode =>
		list.map((node, index) => {
			const key = `${path}-${index}`
			if (node.type === 'literal') {
				return (
					<Typography
						key={key}
						variant='body2'
						color='text.secondary'
						component='span'
						sx={{ flex: 'none', userSelect: 'none', whiteSpace: 'pre' }}
					>
						{node.text}
					</Typography>
				)
			}
			if (node.type === 'segment') return <Fragment key={key}>{renderSegment(node.name)}</Fragment>
			return <Fragment key={key}>{renderNodes(node.children, key)}</Fragment>
		})

	return <SegmentedBox>{renderNodes(nodes, 'root')}</SegmentedBox>
}
