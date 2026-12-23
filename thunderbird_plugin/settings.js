// Общие настройки фоновой страницы и страницы настроек: значения из
// storage.local перекрывают CONFIG из config.js.
const SETTING_KEYS = ["server", "token", "intervalMinutes"];

// getSettings возвращает действующие настройки. Пустой адрес сервера и
// интервал означают «как в config.js», а пустой токен — «без токена»:
// его пользователь может очистить осознанно.
async function getSettings() {
  const stored = await browser.storage.local.get(SETTING_KEYS);
  const minutes = Number(stored.intervalMinutes);
  return {
    server: String(stored.server || CONFIG.server).replace(/\/+$/, ""),
    token: stored.token !== undefined ? String(stored.token) : CONFIG.token,
    intervalMinutes: Number.isInteger(minutes) && minutes >= 5 ? minutes : CONFIG.intervalMinutes,
  };
}

// Шаблон разрешения для адреса сервера: http://host:port/*
function originPattern(server) {
  return new URL(server).origin + "/*";
}
