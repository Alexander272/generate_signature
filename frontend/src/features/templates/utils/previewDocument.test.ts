import { describe, expect, it } from 'vitest'

import { buildPreviewDocument, PREVIEW_IFRAME_SANDBOX } from './previewDocument'

describe('buildPreviewDocument', () => {
	it('wraps a fragment into a full document', () => {
		const doc = buildPreviewDocument('<table><tr><td>подпись</td></tr></table>')
		expect(doc.startsWith('<!doctype html><html>')).toBe(true)
		expect(doc).toContain('<table><tr><td>подпись</td></tr></table>')
		expect(doc).toContain('</body></html>')
	})

	it('blocks link navigation in CSS and by click interception', () => {
		const doc = buildPreviewDocument('<a href="https://example.com">ссылка</a>')
		expect(doc).toContain('a{pointer-events:none;cursor:default}')
		expect(doc).toContain("addEventListener('click'")
		expect(doc).toContain('preventDefault()')
	})

	it('does not double-wrap full documents and passes empty input through', () => {
		const full = '<!doctype html><html><body>готово</body></html>'
		expect(buildPreviewDocument(full)).toBe(full)
		expect(buildPreviewDocument('')).toBe('')
	})

	it('sandbox allows scripts but not same-origin or top navigation', () => {
		expect(PREVIEW_IFRAME_SANDBOX).toBe('allow-scripts')
		expect(PREVIEW_IFRAME_SANDBOX).not.toContain('allow-same-origin')
		expect(PREVIEW_IFRAME_SANDBOX).not.toContain('allow-top-navigation')
		expect(PREVIEW_IFRAME_SANDBOX).not.toContain('allow-popups')
	})
})
