// Sandbox для iframe превью: allow-scripts нужен перехвату кликов внутри
// документа (см. buildPreviewDocument). Осознанно БЕЗ allow-same-origin,
// allow-top-navigation, allow-popups и allow-forms: документ в непрозрачном
// origin, не достучится до родителя и не уведёт верхнее окно по ссылке.
// Родитель достучаться до contentDocument в таком sandbox тоже не может —
// это и есть изоляция превью.
export const PREVIEW_IFRAME_SANDBOX = 'allow-scripts'

/**
 * Оборачивает HTML-фрагмент превью от бэка в полноценный документ с
 * заблокированными ссылками: переход по ссылкам в превью не нужен,
 * а случайный клик не должен уводить iframe на внешний сайт.
 *
 * Два слоя защиты:
 *  1. CSS `a { pointer-events: none }` — ссылка вообще не кликабельна;
 *  2. capture-перехват click/submit внутри документа — закрывает кейсы,
 *     где pointer-events переопределён инлайн-стилем, и активацию с
 *     клавиатуры (Enter по сфокусированной ссылке шлёт тот же click).
 *
 * Полные документы (уже с <html>) не оборачиваются — на входе сейчас
 * только фрагменты таблиц от бэка.
 */
export function buildPreviewDocument(html: string): string {
	if (!html) return html
	if (/<html[\s>]/i.test(html)) return html
	return `<!doctype html><html><head><meta charset="utf-8"><style>a{pointer-events:none;cursor:default}</style></head><body>${html}<script>document.addEventListener('click',function(e){var t=e.target;var a=t&&t.closest?t.closest('a'):null;if(a)e.preventDefault()},true);document.addEventListener('submit',function(e){e.preventDefault()},true)</script></body></html>`
}
