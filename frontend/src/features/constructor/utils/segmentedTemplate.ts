// Сегментный шаблон параметра (ParamSpec.template): значение собирается
// из редактируемых сегментов {name} и литералов между ними. Часть шаблона
// в [квадратных скобках] необязательна: выпадает из сборки, пока все её
// сегменты пустые (напр. "{main}[ (доб. {ext})]").

export type TemplateNode =
	| { type: 'literal'; text: string }
	| { type: 'segment'; name: string }
	| { type: 'optional'; children: TemplateNode[] }

export function parseTemplate(template: string): TemplateNode[] {
	let index = 0

	const parseNodes = (insideOptional: boolean): TemplateNode[] => {
		const nodes: TemplateNode[] = []
		let literal = ''
		const flushLiteral = () => {
			if (literal) {
				nodes.push({ type: 'literal', text: literal })
				literal = ''
			}
		}
		while (index < template.length) {
			const ch = template[index]
			if (ch === ']' && insideOptional) {
				index++
				break
			}
			if (ch === '[') {
				flushLiteral()
				index++
				nodes.push({ type: 'optional', children: parseNodes(true) })
				continue
			}
			if (ch === '{') {
				const close = template.indexOf('}', index)
				if (close > index + 1) {
					flushLiteral()
					nodes.push({ type: 'segment', name: template.slice(index + 1, close) })
					index = close + 1
					continue
				}
			}
			literal += ch
			index++
		}
		flushLiteral()
		return nodes
	}

	return parseNodes(false)
}

const segmentNamesOf = (nodes: TemplateNode[]): string[] =>
	nodes.flatMap(node =>
		node.type === 'segment' ? [node.name] : node.type === 'optional' ? segmentNamesOf(node.children) : [],
	)

export function assembleTemplate(nodes: TemplateNode[], values: Record<string, string>): string {
	// Обязательный сегмент пуст — собранное значение пустое целиком
	// (иначе email без ящика выглядел бы как "@sealur.ru" и не скрывался).
	const requiredMissing = nodes.some(
		node => node.type === 'segment' && (values[node.name] ?? '').trim() === '',
	)
	if (requiredMissing) return ''

	const assemble = (list: TemplateNode[]): string =>
		list
			.map(node => {
				if (node.type === 'literal') return node.text
				if (node.type === 'segment') return values[node.name] ?? ''
				// Необязательная группа включается, только если хоть один её сегмент заполнен.
				const hasValue = segmentNamesOf(node.children).some(name => (values[name] ?? '').trim() !== '')
				return hasValue ? assemble(node.children) : ''
			})
			.join('')
	return assemble(nodes)
}

/**
 * Дефолт параметра для createBlock: шаблон собирается из дефолтных значений
 * сегментов, только если все обязательные (не в [скобках]) сегменты заполнены.
 * Телефон с предзаполненным основным номером так получает значение сразу,
 * а email с пустым ящиком не превращается в "@домен" в конфиге.
 */
export function templateDefaults(nodes: TemplateNode[], defaults: Record<string, string>): string | undefined {
	const required = nodes.flatMap(node => (node.type === 'segment' ? [node.name] : []))
	if (!required.every(name => (defaults[name] ?? '').trim() !== '')) return undefined
	return assembleTemplate(nodes, defaults)
}

const escapeRegExp = (text: string): string => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

/**
 * Разобрать собранное значение обратно по сегменты (для инициализации
 * редактора). Не совпало с шаблоном — возвращаются defaults сегментов.
 */
export function parseTemplateValue(
	nodes: TemplateNode[],
	value: string,
	defaults: Record<string, string>,
): Record<string, string> {
	const names: string[] = []
	const toPattern = (list: TemplateNode[]): string =>
		list
			.map(node => {
				if (node.type === 'literal') return escapeRegExp(node.text)
				if (node.type === 'segment') {
					names.push(node.name)
					return '([\\s\\S]*?)'
				}
				return `(?:${toPattern(node.children)})?`
			})
			.join('')

	if (!value) return { ...defaults }
	const match = value.match(new RegExp(`^${toPattern(nodes)}$`))
	if (!match) return { ...defaults }

	const result: Record<string, string> = { ...defaults }
	names.forEach((name, i) => {
		if (match[i + 1] !== undefined) result[name] = match[i + 1]
	})
	return result
}
