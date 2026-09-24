import { useEffect, useState } from 'react'
import { Box, CircularProgress } from '@mui/material'

import { useAppSelector } from '@/hooks/redux'
import { getBlocks } from '../constructorSlice'
import { useRenderBlocksMutation } from '../api/templateApiSlice'
import { useDebounce } from '@/hooks/useDebounce'
import { serializeStructure } from '../utils/serialize'
import type { Block } from '../types/block'

export const TemplatePreview = () => {
	const blocks = useAppSelector(getBlocks)
	const [render, { isLoading }] = useRenderBlocksMutation()
	const [html, setHtml] = useState('')

	const stableBlocks = useDebounce(blocks, 300) as Block[]

	useEffect(() => {
		if (!stableBlocks.length) {
			setHtml('')
			return
		}
		let cancelled = false
		render({ structure: serializeStructure(stableBlocks) }).then(res => {
			if (!cancelled && res.data) setHtml(res.data as string)
		})
		return () => {
			cancelled = true
		}
	}, [stableBlocks, render])

	return (
		<Box height={'100%'} display={'flex'} flexDirection={'column'}>
			{isLoading && (
				<Box display={'flex'} justifyContent={'center'} p={2}>
					<CircularProgress size={24} />
				</Box>
			)}
			<Box flexGrow={1}>
				{html ? (
					<iframe
						title='Предпросмотр'
						style={{ width: '100%', height: '100%', border: 'none' }}
						srcDoc={html}
					/>
				) : (
					<Box p={4} textAlign={'center'} color='text.disabled'>
						Превью появится после добавления блоков
					</Box>
				)}
			</Box>
		</Box>
	)
}