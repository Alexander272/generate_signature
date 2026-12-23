import { memo, useLayoutEffect } from 'react'
import { Box } from '@mui/material'
import type { CellComponent, Column } from 'react-datasheet-grid'

import { Switch } from '@/components/Switch/Switch'

// Значения, которые при вставке (paste) считаются false; остальные — true.
// YES/NO — формат copyValue ниже, вставка — обратная операция.
const FALSY = [
	'',
	'false',
	'no',
	'off',
	'disabled',
	'0',
	'n',
	'f',
	'unchecked',
	'undefined',
	'null',
	'wrong',
	'negative',
]

// Ячейка-переключатель: ведёт себя как библиотечный checkboxColumn
// (фокус/Enter переключает значение и остаётся в ячейке, клик по
// неактивной ячейке переключает сразу), но рендерит проектный Switch.
const SwitchComponent: CellComponent<boolean, any> = memo(({ focus, rowData, setRowData, active, stopEditing, disabled }) => {
	// eslint-disable-next-line react-hooks/exhaustive-deps
	useLayoutEffect(() => {
		if (focus) {
			setRowData(!rowData)
			stopEditing({ nextRow: false })
		}
	}, [focus, stopEditing])

	return (
		<Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'center', width: '100%', height: '100%' }}>
			<Switch
				checked={Boolean(rowData)}
				disabled={disabled}
				// Переключение — в onMouseDown/focus-эффекте выше; onChange глушим,
				// иначе клик дёрнет значение дважды.
				onMouseDown={() => {
					if (!active) setRowData(!rowData)
				}}
				onChange={() => undefined}
				slotProps={{ input: { tabIndex: -1, 'aria-label': 'Включить' } }}
			/>
		</Box>
	)
})

export const switchColumn: Partial<Column<boolean, any, string>> = {
	component: SwitchComponent,
	deleteValue: () => false,
	copyValue: ({ rowData }) => (rowData ? 'YES' : 'NO'),
	pasteValue: ({ value }) => !FALSY.includes(value.toLowerCase()),
	isCellEmpty: ({ rowData }) => !rowData,
}
