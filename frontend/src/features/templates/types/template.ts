// Типы бэкенд-контракта шаблонов (backend/internal/models).
// Единый источник правды — Go-модели и каталог кирпичиков бэкенда;
// фронтовый реестр пресетов больше не дублируется.

export interface BlockTheme {
	fontStack?: string
	accentColor?: string
	dividerColor?: string
	surfaceBg?: string
	cellBg?: string
	borderColor?: string
	textColor?: string
	mutedColor?: string
	linkColor?: string
	spacingPx?: number
}

export interface TemplateBlock {
	instanceId: string
	brick: string
	enabled: boolean
	theme?: BlockTheme
	config?: Record<string, unknown>
	/** Дочерние блоки контейнеров: каждая последовательность — колонка. */
	columns?: TemplateBlock[][]
}

export interface Template {
	id: string
	name: string
	description: string
	blocks: TemplateBlock[]
	/**
	 * Общие значения полей шаблона (companyName, companyWebsite, companyLogoUrl и др.):
	 * заполняются один раз на шаблоне и подмешиваются под значения строки при рендере.
	 * Непустое значение строки/CSV побеждает, пустое — берётся отсюда.
	 */
	defaultValues?: Record<string, unknown>
	isActive: boolean
	createdAt: string
	updatedAt: string
}

export interface TemplateInput {
	name: string
	description: string
	blocks: TemplateBlock[]
	defaultValues?: Record<string, unknown>
	isActive?: boolean
}
