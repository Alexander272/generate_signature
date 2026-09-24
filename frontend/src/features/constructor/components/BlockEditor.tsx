import { Divider, Stack, Typography } from '@mui/material'

import { useAppDispatch, useAppSelector } from '@/hooks/redux'
import { getSelectedBlock, updateBlockVariables } from '../constructorSlice'
import { blockRegistry } from '../registry/blockRegistry'
import { FieldRenderer } from './fields/FieldRenderer'

export const BlockEditor = () => {
	const dispatch = useAppDispatch()
	const block = useAppSelector(getSelectedBlock)

	if (!block) {
		return (
			<Stack spacing={2} p={2}>
				<Typography variant='body1' color='text.secondary'>
					Выберите блок, чтобы настроить его переменные.
				</Typography>
			</Stack>
		)
	}

	const definition = blockRegistry[block.type]
	if (!definition) return null

	const updateVariable = (key: string, value: unknown) => {
		dispatch(updateBlockVariables({ id: block.id, variables: { ...block.variables, [key]: value } }))
	}

	return (
		<Stack spacing={2} p={2}>
			<Typography variant='h6'>
				{definition.icon} {definition.label}
			</Typography>
			<Divider />
			{definition.editorFields.map(field => (
				<div key={field.key}>
					<FieldRenderer field={field} value={block.variables[field.key]} onChange={v => updateVariable(field.key, v)} />
				</div>
			))}
		</Stack>
	)
}