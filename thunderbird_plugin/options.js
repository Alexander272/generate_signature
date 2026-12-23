// Страница настроек: адрес сервера, токен и интервал. Адрес сохраняется
// только вместе с разрешением на доступ к нему (broad host permission
// запрашивается у пользователя при сохранении).

const serverInput = document.getElementById('server')
const tokenInput = document.getElementById('token')
const intervalInput = document.getElementById('interval')
const msg = document.getElementById('msg')
const say = (text) => { msg.textContent = text }

// Показать/скрыть токен. Обработчик живёт здесь, а не в options.html:
// встроенные скрипты на страницах расширения блокирует CSP (script-src 'self').
const toggleToken = document.getElementById('toggleToken')
if (toggleToken) {
	toggleToken.onclick = () => {
		tokenInput.type = tokenInput.type === 'password' ? 'text' : 'password'
	}
}

;(async () => {
	const s = await getSettings()
	serverInput.value = s.server
	tokenInput.value = s.token
	intervalInput.value = s.intervalMinutes
})()

// Проверяем поля до запроса разрешения: permissions.request должен
// вызываться прямо из обработчика клика, без await перед ним.
function readForm() {
	const server = serverInput.value.trim().replace(/\/+$/, '')
	let origin
	try {
		const url = new URL(server)
		if (!/^https?:$/.test(url.protocol)) throw new Error('protocol')
		origin = originPattern(server)
	} catch (err) {
		say('Адрес сервера: укажите полный адрес, например https://signatures.example.com')
		return null
	}
	const minutes = Number(intervalInput.value)
	if (!Number.isInteger(minutes) || minutes < 5 || minutes > 1440) {
		say('Интервал: целое число от 5 до 1440.')
		return null
	}
	return { server, origin, token: tokenInput.value.trim(), intervalMinutes: minutes }
}

// Любой ответ сервера (даже 404 для неизвестного адреса) значит, что связь
// есть. Исключение TypeError — сервер недоступен или не разрешил запрос.
async function checkConnection({ server, token }) {
	try {
		const headers = token ? { Authorization: `Bearer ${token}` } : {}
		await fetch(`${server}${CONFIG.path}?email=check%40invalid.example`, { headers })
		say('Сохранено. Сервер доступен.')
	} catch (err) {
		say('Сохранено, но запрос к серверу не прошёл: адрес недоступен или сервер не разрешает запросы расширения (CORS).')
	}
}

document.getElementById('save').onclick = () => {
	const form = readForm()
	if (!form) return
	say('Запрашиваю доступ к серверу…')
	browser.permissions.request({ origins: [form.origin] }).then(
		async (granted) => {
			await browser.storage.local.set({
				server: form.server,
				token: form.token,
				intervalMinutes: form.intervalMinutes,
			})
			if (!granted) {
				say('Сохранено, но доступ к серверу не разрешён — подписи обновляться не будут.')
				return
			}
			await checkConnection(form)
		},
		(err) => say('Не удалось запросить доступ: ' + err.message),
	)
}

document.getElementById('sync').onclick = async () => {
	say('Обновляю…')
	try {
		await browser.runtime.sendMessage({ type: 'syncNow' })
		say('Готово. Подробности в консоли расширения.')
	} catch (err) {
		say('Не удалось: ' + err.message)
	}
}
