import { useEffect } from 'react'
import { Box, Grid, Paper, Typography } from '@mui/material'
import { useSearchParams } from 'react-router'

import { useAppDispatch, useAppSelector } from '@/hooks/redux'
import { getConstructorState, setTemplate } from '@/features/constructor/constructorSlice'
import { useGetTemplateByIdQuery } from '@/features/constructor/api/templateApiSlice'
import { BlockCatalog } from '@/features/constructor/components/BlockCatalog'
import { BlocksCanvas } from '@/features/constructor/components/BlocksCanvas'
import { BlockEditor } from '@/features/constructor/components/BlockEditor'
import { TemplatePreview } from '@/features/constructor/components/TemplatePreview'
import { TemplateToolbar } from '@/features/constructor/components/TemplateToolbar'
import { BoxFallback } from '@/components/Fallback/BoxFallback'

export const ConstructorPage = () => {
	const dispatch = useAppDispatch()
	const [searchParams] = useSearchParams()
	const id = searchParams.get('id')
	const parsedId = id ? Number(id) : null
	const { isDirty } = useAppSelector(getConstructorState)

	const { data, isSuccess, isFetching } = useGetTemplateByIdQuery(parsedId as number, { skip: !parsedId })

	useEffect(() => {
		if (isSuccess && data?.data && !isDirty) {
			dispatch(
				setTemplate({
					id: data.data.id,
					name: data.data.name,
					description: data.data.description,
					blocks: data.data.blocks,
				})
			)
		}
	}, [isSuccess, data, dispatch, parsedId, isDirty])

	return <ConstructorLayout loading={Boolean(parsedId) && isFetching && !isSuccess} />
}

const ConstructorLayout = ({ loading }: { loading: boolean }) => {
	return (
		<Box height={'100%'} display={'flex'} flexDirection={'column'} gap={2} overflow={'hidden'}>
			<Paper variant='outlined' sx={{ p: 2, borderRadius: 2 }}>
				<TemplateToolbar />
			</Paper>

			{loading ? (
				<Paper variant='outlined' sx={{ p: 4 }}>
					<BoxFallback />
				</Paper>
			) : (
				<Grid container spacing={2} flexGrow={1} style={{ minHeight: 0 }} overflow={'hidden'}>
					{/* Каталог блоков */}
					<Grid size={{ md: 3 }} display={'flex'} flexDirection={'column'} style={{ minHeight: 0 }}>
						<Paper variant='outlined' sx={{ flexGrow: 1, overflow: 'auto', borderRadius: 2 }}>
							<Typography variant='subtitle2' p={1.5} pb={0} color='text.secondary'>
								Блоки
							</Typography>
							<BlockCatalog />
						</Paper>
					</Grid>

					{/* Холст + предпросмотр */}
					<Grid
						size={{ md: 5 }}
						display={'flex'}
						flexDirection={'column'}
						spacing={0}
						style={{ minHeight: 0 }}
						gap={2}
					>
						<Paper
							variant='outlined'
							sx={{ flexGrow: 1, flexBasis: 0, overflow: 'auto', p: 1.5, borderRadius: 2 }}
						>
							<Typography variant='subtitle2' mb={1} color='text.secondary'>
								Структура шаблона
							</Typography>
							<BlocksCanvas />
						</Paper>
						<Paper variant='outlined' sx={{ p: 1.5, borderRadius: 2 }}>
							<Typography variant='subtitle2' mb={1} color='text.secondary'>
								Предпросмотр
							</Typography>
							<TemplatePreview />
						</Paper>
					</Grid>

					{/* Редактор выбранного блока */}
					<Grid size={{ md: 4 }} style={{ minHeight: 0 }}>
						<Paper variant='outlined' sx={{ height: '100%', overflow: 'auto', borderRadius: 2 }}>
							<BlockEditor />
						</Paper>
					</Grid>
				</Grid>
			)}
		</Box>
	)
}

export default ConstructorPage