import { useState, type FC } from 'react'
import { Autocomplete, Box, Button, IconButton, Stack, TextField, Tooltip, Typography } from '@mui/material'
import { XIcon } from 'lucide-mui'

import type { BlockTheme } from '@/features/templates/types/template'

type ThemeColorKey = Exclude<keyof BlockTheme, 'spacingPx' | 'fontStack'>

// Порядок полей фиксирован каталогом брика (spec.themeFields с бэка):
// здесь только подписи. Основные цвета показываются сразу, остальные —
// под спойлером «Ещё N цветов».
const COLOR_FIELDS: { key: ThemeColorKey; label: string }[] = [
	{ key: 'accentColor', label: 'Акцент' },
	{ key: 'dividerColor', label: 'Разделитель' },
	{ key: 'surfaceBg', label: 'Фон блока' },
	{ key: 'cellBg', label: 'Фон ячеек' },
	{ key: 'borderColor', label: 'Рамка' },
	{ key: 'textColor', label: 'Текст' },
	{ key: 'mutedColor', label: 'Приглушённый' },
	{ key: 'linkColor', label: 'Ссылки' },
]
const MAIN_COLOR_KEYS: ReadonlySet<string> = new Set(['accentColor', 'surfaceBg', 'cellBg', 'textColor'])

// Шахматный фон неустановленного цвета (значение берётся из родительской темы).
const CHECKER =
	'linear-gradient(45deg, #cbd5e1 25%, transparent 25%), linear-gradient(-45deg, #cbd5e1 25%, transparent 25%), linear-gradient(45deg, transparent 75%, #cbd5e1 75%), linear-gradient(-45deg, transparent 75%, #cbd5e1 75%)'

const FONT_STACKS = [
	'Arial,Helvetica,sans-serif',
	'Verdana,Geneva,sans-serif',
	'Tahoma,Geneva,sans-serif',
	"'Segoe UI',Arial,sans-serif",
	'Georgia,serif',
	"'Times New Roman',Times,serif",
	"'Courier New',Courier,monospace",
]

// --- Производные пресеты -------------------------------------------------
// Пресеты не жёсткие палитры, а преобразования текущей эффективной темы:
// якорь (акцент/текст) сохраняется, пересчитываются фон, рамка и прочие
// производные цвета. Так пресет не затирает фирменный цвет блока чужим.

const parseHex = (hex: string): [number, number, number] | null => {
	const m = hex.trim().match(/^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/)
	if (!m) return null
	const raw = m[1]
	const full = raw.length === 3 ? raw.split('').map(c => c + c).join('') : raw
	return [0, 2, 4].map(i => parseInt(full.slice(i, i + 2), 16)) as [number, number, number]
}

const toHex = (rgb: [number, number, number]): string =>
	'#' + rgb.map(v => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, '0')).join('')

// mix(hex, target, weight) — вес целевого цвета 0..1 (tint — к белому, shade — к чёрному).
const mix = (hex: string, target: string, weight: number): string => {
	const a = parseHex(hex)
	const b = parseHex(target)
	if (!a || !b) return hex
	return toHex(a.map((v, i) => v * (1 - weight) + b[i] * weight) as [number, number, number])
}
const tint = (hex: string, weight: number) => mix(hex, '#ffffff', weight)
const shade = (hex: string, weight: number) => mix(hex, '#000000', weight)

type PresetValues = Partial<Record<ThemeColorKey, string>>

interface ThemePreset {
	id: string
	label: string
	// Фон кружка-пресета, выведен из тех же цветов (градиент фон/акцент).
	background: string
	// Значения цветов пресета; '' — сбросить поле в «по умолчанию».
	values: PresetValues
}

// Строит пресеты от эффективной темы eff (все ключи заполнены: своё → предок → дефолт).
const buildPresets = (eff: Record<ThemeColorKey, string>): ThemePreset[] => {
	const accent = eff.accentColor || eff.textColor || '#042e60'
	const text = eff.textColor || '#222222'
	const muted = eff.mutedColor || '#555555'

	const light: PresetValues = {
		accentColor: accent,
		dividerColor: tint(accent, 0.38),
		surfaceBg: tint(accent, 0.93),
		cellBg: '#ffffff',
		borderColor: tint(accent, 0.84),
		textColor: text,
		mutedColor: muted,
		linkColor: accent,
	}
	const mono: PresetValues = {
		accentColor: text,
		dividerColor: tint(text, 0.55),
		surfaceBg: tint(text, 0.95),
		cellBg: '#ffffff',
		borderColor: tint(text, 0.82),
		textColor: text,
		mutedColor: tint(text, 0.35),
		linkColor: text,
	}
	const dark: PresetValues = {
		accentColor: tint(accent, 0.45),
		dividerColor: shade(accent, 0.35),
		surfaceBg: shade(accent, 0.78),
		cellBg: shade(accent, 0.58),
		borderColor: shade(accent, 0.35),
		textColor: tint(accent, 0.92),
		mutedColor: tint(accent, 0.62),
		linkColor: tint(accent, 0.55),
	}
	const clean: PresetValues = {
		accentColor: accent,
		dividerColor: '',
		surfaceBg: '',
		cellBg: '',
		borderColor: '',
		textColor: text,
		mutedColor: '',
		linkColor: accent,
	}

	const circle = (values: PresetValues) =>
		`linear-gradient(135deg, ${values.surfaceBg || '#ffffff'} 50%, ${values.accentColor || accent} 50%)`

	return [
		{ id: 'light', label: 'Светлый фирменный — от текущего акцента', background: circle(light), values: light },
		{ id: 'mono', label: 'Монохром — от текущего текста', background: circle(mono), values: mono },
		{ id: 'dark', label: 'Тёмный — от текущего акцента', background: circle(dark), values: dark },
		{ id: 'clean', label: 'Без фона (акцент и текст текущие)', background: '#ffffff', values: clean },
	]
}

interface ThemeSwatchProps {
	label: string
	/** Собственное значение поля блока (пусто — наследуется). */
	value: string
	/** Фактически используемое значение: своё, иначе предка, иначе дефолт бэка. */
	effectiveValue: string
	/** Откуда effectiveValue при пустом своём: «по умолчанию» или «от родителя». */
	effectiveHint?: string
	onChange: (value: string) => void
	onClear: () => void
}

// Свотч цвета: квадратик фактического цвета (шахматка только если пусто
// и там, и в дефолте) + имя + hex используемого значения; клик по карточке
// открывает системный color-picker (невидимый input на всю карточку),
// крестик сбрасывает поле в дефолт.
const ThemeSwatch: FC<ThemeSwatchProps> = ({ label, value, effectiveValue, effectiveHint, onChange, onClear }) => {
	const shown = value || effectiveValue
	return (
	<Box
		component='label'
		sx={theme => ({
			position: 'relative',
			display: 'flex',
			alignItems: 'center',
			gap: 1,
			p: '7px 9px',
			border: '1px solid',
			borderColor: 'divider',
			borderRadius: `${2 * +theme.shape.borderRadius}px`,
			bgcolor: 'background.paper',
			cursor: 'pointer',
			'&:hover': { borderColor: 'text.secondary', bgcolor: 'action.hover' },
		})}
	>
		<Box
			sx={{
				width: 26,
				height: 26,
				borderRadius: 1,
				flexShrink: 0,
				border: '1px solid rgba(0,0,0,0.12)',
				bgcolor: shown || 'transparent',
				backgroundImage: shown ? undefined : CHECKER,
				backgroundSize: shown ? undefined : '8px 8px',
				backgroundPosition: shown ? undefined : '0 0, 0 4px, 4px -4px, -4px 0',
			}}
		/>
		<Stack spacing={0} sx={{ minWidth: 0, flexGrow: 1 }}>
			<Typography noWrap sx={{ fontSize: 12, fontWeight: 500 }}>
				{label}
			</Typography>
			<Typography
				noWrap
				color='text.secondary'
				sx={{ fontSize: 11, fontFamily: 'ui-monospace, monospace' }}
			>
				{value
					? value.toUpperCase()
					: effectiveValue
						? `${effectiveValue.toUpperCase()} · ${effectiveHint ?? 'по умолчанию'}`
						: 'По умолчанию'}
			</Typography>
		</Stack>
		{value && (
			<IconButton
				size='small'
				onMouseDown={e => {
					e.preventDefault()
					e.stopPropagation()
				}}
				onClick={e => {
					e.preventDefault()
					e.stopPropagation()
					onClear()
				}}
				sx={{ zIndex: 2, p: 0.25, flexShrink: 0 }}
			>
				<XIcon sx={{ fontSize: 12 }} />
			</IconButton>
		)}
		<input
			type='color'
			value={value || '#000000'}
			onChange={e => onChange(e.target.value)}
			style={{
				position: 'absolute',
				inset: 0,
				width: '100%',
				height: '100%',
				opacity: 0,
				cursor: 'pointer',
				zIndex: 1,
			}}
		/>
	</Box>
	)
}

interface Props {
	theme?: BlockTheme
	/** Ключи темы, реально используемые этим кирпичом (spec.themeFields с бэка). */
	relevantFields: string[]
	/** Дефолтная тема бэка (GET /bricks themeDefaults) — нижний слой каскада. */
	themeDefaults?: BlockTheme
	/** Темы предков от корня к родителю — показ фактических значений при unset у блока. */
	ancestorThemes?: BlockTheme[]
	/** Название шага темы в контексте кирпича («Отступ между колонками (px)» у карточки). */
	spacingLabel?: string
	onChange: (theme: BlockTheme | undefined) => void
}

// Расширенные настройки блока (тема): геометрия и шрифт — сверху, готовые
// палитры, свотчи основных цветов плиткой и второстепенные под спойлером.
// Показываются только поля из relevantFields: тема блока, не влияющая на
// его рендер (напр. фон ячеек у kvRow), в UI не появляется вовсе.
export const ThemeEditor: FC<Props> = ({ theme, relevantFields, themeDefaults, ancestorThemes, spacingLabel, onChange }) => {
	const [showExtra, setShowExtra] = useState(false)

	const relevant = new Set(relevantFields)
	const colorFields = COLOR_FIELDS.filter(field => relevant.has(field.key))
	const mainFields = colorFields.filter(field => MAIN_COLOR_KEYS.has(field.key))
	const extraFields = colorFields.filter(field => !MAIN_COLOR_KEYS.has(field.key))
	const hasSpacing = relevant.has('spacingPx')
	const hasFont = relevant.has('fontStack')

	const setValue = (key: keyof BlockTheme, value: string | number | undefined) => {
		const next = { ...(theme ?? {}) }
		if (value === undefined || value === '') delete next[key]
		else (next as Record<string, unknown>)[key] = value
		onChange(Object.keys(next).length ? (next as BlockTheme) : undefined)
	}

	const colorValue = (key: ThemeColorKey): string =>
		typeof theme?.[key] === 'string' ? (theme[key] as string) : ''

	// Значение, наследуемое блоком: ближайший предок снизу вверх, иначе дефолт бэка.
	const inheritedString = (key: keyof BlockTheme): string => {
		for (let i = (ancestorThemes?.length ?? 0) - 1; i >= 0; i--) {
			const value = ancestorThemes?.[i]?.[key]
			if (value !== undefined && value !== '') return String(value)
		}
		const fallback = themeDefaults?.[key]
		return fallback !== undefined ? String(fallback) : ''
	}
	const fromAncestor = (key: keyof BlockTheme): boolean =>
		(ancestorThemes ?? []).some(t => t[key] !== undefined && t[key] !== '')

	// Эффективные цвета для вывода пресетов: с собственными значениями блока
	// и без них (вторая база — для определения активного пресета).
	const effectiveColors = (includeOwn: boolean): Record<ThemeColorKey, string> =>
		Object.fromEntries(
			COLOR_FIELDS.map(({ key }) => [key, (includeOwn ? colorValue(key) : '') || inheritedString(key)]),
		) as Record<ThemeColorKey, string>
	const presets = buildPresets(effectiveColors(true))
	const basePresets = buildPresets(effectiveColors(false))

	const isPresetActive = (presetId: string) => {
		const preset = basePresets.find(p => p.id === presetId)
		if (!preset) return false
		return Object.entries(preset.values).every(([key, value]) => {
			if (!relevant.has(key)) return true
			return colorValue(key as ThemeColorKey).toLowerCase() === (value ?? '').toLowerCase()
		})
	}

	const applyPreset = (preset: ThemePreset) => {
		const next = { ...(theme ?? {}) }
		for (const [key, value] of Object.entries(preset.values)) {
			if (!relevant.has(key)) continue
			if (!value) delete (next as Record<string, unknown>)[key]
			else (next as Record<string, unknown>)[key] = value
		}
		onChange(Object.keys(next).length ? next : undefined)
	}

	if (relevantFields.length === 0) return null

	const renderSwatches = (fields: typeof COLOR_FIELDS) => (
		<Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 1 }}>
			{fields.map(({ key, label }) => {
				const own = colorValue(key)
				return (
					<ThemeSwatch
						key={key}
						label={label}
						value={own}
						effectiveValue={own || inheritedString(key)}
						effectiveHint={fromAncestor(key) ? 'от родителя' : 'по умолчанию'}
						onChange={value => setValue(key, value)}
						onClear={() => setValue(key, undefined)}
					/>
				)
			})}
		</Box>
	)

	return (
		<Stack spacing={1.25} sx={{ pt: 1 }}>
			<Stack direction='row' spacing={1} sx={{ alignItems: 'center' }}>
				<Typography variant='subtitle2'>Тема блока</Typography>
				{theme && Object.keys(theme).length > 0 && (
					<Button size='small' onClick={() => onChange(undefined)}>
						Сбросить
					</Button>
				)}
			</Stack>

			{(hasSpacing || hasFont) && (
				<Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 1 }}>
					{hasSpacing && (
						<TextField
							size='small'
							type='number'
							label={spacingLabel ?? 'Базовый шаг (px)'}
							placeholder={themeDefaults?.spacingPx != null ? String(themeDefaults.spacingPx) : '12'}
							value={theme?.spacingPx ?? ''}
							onChange={e =>
								setValue('spacingPx', e.target.value === '' ? undefined : Number(e.target.value))
							}
						/>
					)}
					{hasFont && (
						<Autocomplete
							freeSolo
							size='small'
							options={FONT_STACKS}
							// Поле заполнено эффективным стеком (своё → предка → дефолт):
							// пустой ввод означал бы «не задан», а шрифт используется всегда.
							// Правка пишется в тему блока, очистка возвращает наследованное.
							value={theme?.fontStack ?? inheritedString('fontStack')}
							onInputChange={(_, value) => setValue('fontStack', value || undefined)}
							sx={hasSpacing ? undefined : { gridColumn: '1 / -1' }}
							renderInput={params => (
								<TextField
									{...params}
									ref={params.slotProps.input.ref}
									label='Шрифт'
									placeholder={
										themeDefaults?.fontStack ? `По умолчанию (${themeDefaults.fontStack})` : 'По умолчанию'
									}
									slotProps={params.slotProps}
									// Эффективный стек применяется к самому полю — живой образец шрифта.
									sx={{ '& input': { fontFamily: theme?.fontStack || inheritedString('fontStack') || 'inherit' } }}
								/>
							)}
						/>
					)}
				</Box>
			)}

			{colorFields.length > 0 && (
				<>
					{/* Палитры осмысленны только у многокрасочных блоков: у однокрасочных
					    (дисклеймер — только условный muted) пресет почти ничего не меняет. */}
					{colorFields.length >= 2 && (
					<Box
						sx={{
							display: 'flex',
							alignItems: 'center',
							gap: 1,
							bgcolor: 'background.default',
							border: '1px solid',
							borderColor: 'divider',
							borderRadius: 2,
							px: 1.25,
							py: 1,
						}}
					>
						<Typography variant='caption' color='text.secondary' sx={{ flexGrow: 1 }}>
							Готовые палитры:
						</Typography>
						{presets.map(preset => (
							<Tooltip key={preset.id} title={preset.label}>
								<Box
									onClick={() => applyPreset(preset)}
									sx={theme => ({
										width: 22,
										height: 22,
										borderRadius: '50%',
										background: preset.background,
										border: '2px solid',
										borderColor: 'common.white',
										boxShadow: isPresetActive(preset.id)
											? `0 0 0 2px ${theme.palette.primary.main}`
											: '0 0 0 1px',
										color: 'divider',
										cursor: 'pointer',
										flexShrink: 0,
										transition: theme.transitions.create(['box-shadow', 'transform']),
										'&:hover': { transform: 'scale(1.12)' },
									})}
								/>
							</Tooltip>
						))}
					</Box>
					)}

					{renderSwatches(mainFields)}

					{extraFields.length > 0 && (
						<>
							<Button
								size='small'
								variant='outlined'
								fullWidth
								onClick={() => setShowExtra(!showExtra)}
								sx={{ borderStyle: 'dashed', textTransform: 'none' }}
							>
								{showExtra
									? 'Скрыть дополнительные цвета'
									: `Ещё ${extraFields.length} цвета (${extraFields.map(f => f.label).join(', ')}) ▾`}
							</Button>
							{showExtra && renderSwatches(extraFields)}
						</>
					)}
				</>
			)}
		</Stack>
	)
}
