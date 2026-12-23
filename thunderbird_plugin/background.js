// Для каждой учётной записи запрашивает подпись у сервера и записывает её в Thunderbird.

async function fetchSignature(email, settings) {
	const url = `${settings.server}${CONFIG.path}?email=${encodeURIComponent(email)}`
	const headers = settings.token ? { Authorization: `Bearer ${settings.token}` } : {}
	const resp = await fetch(url, { headers })
	if (resp.status === 404) {
		// Адреса нет в сервисе: подпись не трогаем, но пишем в консоль — чтобы
		// это не было молчаливым.
		console.info(`SignaBlock: ${email} не найден на сервере (404)`)
		return null
	}
	if (!resp.ok) throw new Error(`сервер ответил ${resp.status}`)
	// Ответ сервера: { data: { html, version } } — подпись и её хеш.
	const body = await resp.json()
	const sig = body && body.data
	if (!sig || typeof sig.html !== 'string' || !sig.version) {
		throw new Error('некорректный ответ сервера: ожидались html и version')
	}
	return sig
}

async function syncIdentity(identity, settings) {
	// У некоторых identity (например, в RSS/новостных аккаунтах) email
	// может отсутствовать — такие пропускаем.
	if (!identity.email) return
	const key = `version:${identity.id}`
	const sig = await fetchSignature(identity.email, settings)
	if (!sig) return
	const saved = (await browser.storage.local.get(key))[key]

	const details = {}
	// В текстовом режиме письма подпись теряет оформление.
	if (!identity.composeHtml) details.composeHtml = true
	if (saved !== sig.version) {
		details.signature = sig.html
		details.signatureIsPlainText = false
	}
	if (Object.keys(details).length === 0) return

	await browser.identities.update(identity.id, details)
	if (details.signature !== undefined) {
		await browser.storage.local.set({ [key]: sig.version })
	}
	console.log(`SignaBlock: обновлено для ${identity.email}:`, Object.keys(details).join(', '))
}

// Разрешение на адрес сервера выдаётся на странице настроек; без него fetch
// падает с TypeError, поэтому проверяем заранее и пишем понятное сообщение.
async function hasServerAccess(server) {
	try {
		return await browser.permissions.contains({ origins: [originPattern(server)] })
	} catch (err) {
		return false
	}
}

async function syncAll() {
	const settings = await getSettings()
	if (!settings.server) {
		console.info('SignaBlock: не задан адрес сервера (настройки расширения)')
		return
	}
	if (!(await hasServerAccess(settings.server))) {
		console.warn(`SignaBlock: нет разрешения на ${settings.server} — откройте настройки расширения и нажмите «Сохранить»`)
		return
	}
	for (const identity of await browser.identities.list()) {
		try {
			await syncIdentity(identity, settings)
		} catch (err) {
			// Сервер недоступен или ошибка: текущая подпись остаётся как была.
			console.error(`SignaBlock: ${identity.email}:`, err)
		}
	}
}

// create с тем же именем заменяет старый будильник новым периодом.
async function scheduleSync() {
	const { intervalMinutes } = await getSettings()
	browser.alarms.create('sync', { periodInMinutes: intervalMinutes })
}

browser.alarms.onAlarm.addListener(a => a.name === 'sync' && syncAll())
browser.identities.onCreated.addListener(() => syncAll())
// Настройки поменяли — пересоздаём будильник, а при смене сервера/токена
// сразу перечитываем подписи.
browser.storage.onChanged.addListener((changes, area) => {
	if (area !== 'local' || !SETTING_KEYS.some(key => key in changes)) return
	scheduleSync()
	if ('server' in changes || 'token' in changes) syncAll()
})
// Кнопка «Обновить сейчас» на странице настроек.
browser.runtime.onMessage.addListener(msg => {
	if (msg && msg.type === 'syncNow') return syncAll()
})

scheduleSync()
syncAll()
