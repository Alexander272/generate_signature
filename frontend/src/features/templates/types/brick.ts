import type { BlockTheme } from './template'

// Типы каталога кирпичиков (backend: builder.BrickSpec/FieldSpec).
// Каталог приходит с бэка (GET /v1/bricks) и строит палитру и формы —
// фронтовых дублей определений кирпичиков больше нет.

export type BrickKind = 'row' | 'standalone_block'
export type BrickLevel = 'simple' | 'advanced'
export type ParamType = 'string' | 'int' | 'color' | 'field_ref' | 'items' | 'group' | 'bool'
export type FieldType = 'string' | 'email' | 'phone' | 'url' | 'bool'

// Один редактируемый сегмент сегментного параметра (см. ParamSpec.template).
export interface ParamSegmentSpec {
	name: string
	label?: string
	default?: string
	placeholder?: string
	mask?: string
	flex?: number
	// AllowFieldRef разрешает привязку сегмента к полю данных:
	// значение сегмента может быть "{{ключ}}" (замена поля целиком)
	// или содержать {{ключ}} внутри текста.
	allowFieldRef?: boolean
}

export interface ParamSpec {
	name: string
	label: string
	type: ParamType
	required?: boolean
	default?: unknown
	placeholder?: string
	help?: string
	// IMask-паттерн значения целиком (0 — цифра), напр. +7 (000) 000-00-00.
	mask?: string
	// Многострочный ввод (textarea): переносы строк значимы, напр. абзацы дисклеймера.
	multiline?: boolean
	// Сборка значения из сегментов: "{local}@{domain}", необязательные части
	// в [квадратных скобках] выпадают, пока их сегменты пустые. Рендерится
	// сегментными полями в одной рамке.
	template?: string
	segments?: ParamSegmentSpec[]
	allowFieldRef?: boolean
	// Для type='items': поля одного элемента списка (значение — массив объектов).
	itemFields?: ParamSpec[]
	// Для type='group': вложенные поля группы (значение — один объект, не массив).
	fields?: ParamSpec[]
}

export interface BrickSpec {
	name: string
	title: string
	description: string
	category: string
	kind: BrickKind
	level: BrickLevel
	// Ключи BlockTheme, реально используемые рендером этого кирпича
	// (accentColor, textColor, fontStack, spacingPx…): редактор темы
	// показывает только их. Нет — тема для блока не нужна (баннер).
	themeFields?: string[]
	params: ParamSpec[]
}

export interface FieldSpec {
	key: string
	label: string
	// Короткая подпись для самой подписи (email); не задана — используется label.
	emailLabel?: string
	// Общее значение поля из Template.defaultValues (только в ответе полей
	// конкретного шаблона); пусто — общего значения нет, поле спрашиваем у строки.
	default?: string
	// Демо-значение бэка для превью черновика в конструкторе (/preview);
	// фронт его не использует — значения подставляет бэк при рендере.
	sample?: unknown
	group: string // employee | company | block | template
	type: FieldType
}

export interface BricksResponse {
	bricks: BrickSpec[]
	fields: FieldSpec[]
	/** Дефолтная тема бэка (models.DefaultTheme): фактические значения
	 *  полей темы, не заданных в BlockTheme конкретного блока. */
	themeDefaults?: BlockTheme
}
