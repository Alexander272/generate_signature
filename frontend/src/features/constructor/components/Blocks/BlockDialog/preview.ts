import type { BrickSpec } from '@/features/templates/types/brick'
import type { TemplateBlock } from '@/features/templates/types/template'
import { createBlock } from '@/features/constructor/utils/blocks'

// URL образца только для превью медиа-блока: у bannerRow src без
// дефолта (URL задаёт пользователь), с пустым конфигом рендер пуст —
// в каталоге показываем картинку компании, сам вставляемый блок не трогаем.
const PREVIEW_IMAGE_URL = 'https://cloud.sealur.ru/index.php/s/jGrNdH68tcQqdHW/download'

// Блок для серверного превью каталога: дефолтный конфиг спецификации плюс
// образцы там, где без обязательных данных рендер пуст (медиа без URL,
// дисклеймер без текста, пункты списка/сетки кнопок, пустые колонки
// twoColumns). Образцы живут только здесь, в превью: в ParamSpec.Default
// их класть нельзя — фейковые пункты уехали бы в реальный шаблон.
// В шаблон вставляется чистый createBlock(spec).
export function previewBlockFor(spec: BrickSpec): TemplateBlock {
	const block = createBlock(spec)
	const config = block.config ?? {}

	switch (spec.name) {
		case 'bannerRow':
			block.config = { ...config, src: PREVIEW_IMAGE_URL, alt: config.alt ?? 'Логотип компании' }
			break
		case 'numberedCard':
			block.config = {
				...config,
				title: config.title ?? 'Полезные материалы',
				items: [
					{ text: 'Презентация продукта', href: 'https://sealur.ru/' },
					{ text: 'Тарифы и условия', href: 'https://sealur.ru/' },
				],
			}
			break
		case 'buttonGridCard':
			block.config = {
				...config,
				title: config.title ?? 'Полезные ссылки',
				items: [
					{ text: 'Перейти на сайт', href: 'https://sealur.ru/' },
					{ text: 'Написать в Telegram', href: 'https://t.me/' },
				],
			}
			break
		case 'disclaimerRow':
			if (!config.text) {
				block.config = {
					...config,
					text: 'Настоящим уведомляем, что это демонстрационный текст дисклеймера.\nКаждая строка становится отдельным абзацем.',
				}
			}
			break
		case 'twoColumns':
			block.columns = [
				[
					{
						instanceId: `${block.instanceId}-preview-1`,
						brick: 'textRow',
						enabled: true,
						config: { text: 'Левая колонка' },
					},
				],
				[
					{
						instanceId: `${block.instanceId}-preview-2`,
						brick: 'textRow',
						enabled: true,
						config: { text: 'Правая колонка' },
					},
				],
			]
			break
	}

	return block
}
