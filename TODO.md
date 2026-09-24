# Конструктор подписей — TODO

## Архитектура (фактическая)

```
Frontend (React + MUI, без dnd-kit)     Backend (Go + PostgreSQL)
┌──────────────────────────────┐        ┌──────────────────────────────┐
│ Редактор (/editor)           │        │  GET     /api/templates       │
│  ├─ BlockCatalog (каталог)   │        │  GET     /api/template/:id    │
│  ├─ BlocksCanvas (список)    │ ────►  │  POST    /api/template        │
│  ├─ BlockEditor (переменные) │        │  PUT     /api/template/:id    │
│  └─ Preview (iframe)         │        │  DELETE  /api/template/:id    │
│                              │        │  POST    /api/signature/render│
│ Генератор (/generator)       │        │  POST    /api/template/:id/render
│  └─ выбор шаблона + значения │        │  POST    /api/signature/file   │
│                              │        │  POST    /api/generation       │
│ Автоматизации (/automations) │        │  GET     /api/generations      │
│  └─ наборы данных из CSV     │        │  GET     /api/generation/:id   │
│                              │        │  DELETE  /api/generation/:id   │
│                              │        │  POST    /api/generation/:id/render
└──────────────────────────────┘        └──────────────────────────────┘
```

**Ключевое решение (БЕЗ html/template и react-email):**
- Блоки — это чистый JSON: `Structure → Block → Cell → Atom` (`structure.go`). Атомы —
  простые объекты данных с `value`-плейсхолдерами `{{var}}`.
- HTML собирается Go-кодом построением строк (`render.go`, `strings.Builder`),
  затем минифицируется через `tdewolff/minify`.
- `{{var}}` — собственная подстановка через `substitute()` (+`html.EscapeString`),
  а не синтаксис Go-шаблонов. Тот же механизм даёт условия видимости
  (`conditions: [{var, op: not_empty}]`).
- Переменные блоков (`Block.Variables`) — это «дефолты»; при генерации поверх
  накладываются значения строки/CSV (`mergeDefaults`).
- Фронтенд хранит блоки-пресеты (TS-объекты в `blockRegistry`), раскрывает их в
  атомы при сериализации (`serializeStructure`) и шлёт бэкенду. Бэкенд —
  единственное место, где строится HTML.

## Статус: сделано

### Бэкенд
- [x] PostgreSQL (`127.0.0.1:5436`, db `signatures`), миграции goose (001–007)
- [x] Модель: `Block.Variables`, `Template.Variables` (схема переменных), `Generation`
- [x] Миграции `006` (колонка `variables`, таблица `generations`),
      `007` (сид-структура «Силур» в двухуровневом виде + 17 переменных)
- [x] Рендер из атомов (`render.go`):
  контакты email/phone/mobile/website (mailto/tel/http + метки с цветом),
  ссылки-сетка (`links` из массива), лого/баннер, дисклеймер, произвольный текст,
  условия видимости, подстановка переменных, минификация
- [x] Сервисы: `TemplateService` (RenderById/RenderBlocks/RenderCSV→ZIP),
      `GenerationService` (CRUD + ZIP по сохранённому набору)
- [x] Транспорт: template + generation handlers, `/signature/render{structure|templateId|values}`
- [x] Маппинг CSV: колонки → переменные (`csvColumn`/`varKey`)

### Фронтенд
- [x] Типы + пресеты блоков (`blockRegistry`): header, contacts, links, disclaimer,
      logo, phone, custom — раскрываются в атомы, совпадающие с сид-структурой
- [x] `constructorSlice` без dnd-kit: добавить/удалить/вверх/вниз/выбрать,
      поля-переменные, dirty-флаг
- [x] `templateApiSlice`: CRUD, render, download, CSV bulk + generation endpoints
- [x] Редактор: каталог → холст → панель переменных → живое превью (iframe, debounce 300мс)
- [x] Генератор (`/generator`): шаблон → значения из схемы переменных → превью → HTML
- [x] Автоматизации (`/automations`): список наборов (ZIP/данные/удалить) +
      мастер: CSV → маппинг колонок → сохранить и скачать
- [x] Роуты/шапка; удалены dnd-kit, react-hook-form, react-imask, async-mutex,
      @react-email/code-block; лишние страницы/компоненты удалены
- [x] `tsc -b`, `vite build`, `eslint` — чисто

## Осталось / будущее

### Бэкенд
- [ ] Оптимизация изображений (`internal/services/image.go`):
  base64 `data:image/...` → декодировать → сжать (JPEG ~80, PNG, webp),
  ограничить размер (ширина ≤ ~600px, вес ≤ ~200–300KB); URL — не трогать
- [ ] Применять оптимизацию к атомам `logo`, `banner`, `image` (файл или URL)
- [ ] Ограничение размера загружаемого CSV/ZIP (сейчас без лимита)
- [ ] Валидация структуры на `Create`/`Update` глубже (существующие типы атомов,
      ссылки на переменные)

### Фронтенд
- [ ] Конструктор блоков из простых элементов в интерфейсе (видение #4):
      атомы (текст, контакт, картинка, ссылка, разделитель, кнопка) + ячейки
      multi-column; блок собирается из атомов, а не только из фиксированных пресетов
- [ ] Управление видимостью блока/элемента прямо в превью (тогл) — сейчас только
      через значения переменных
- [ ] Скачивание «примера CSV» с колонками, соответствующими схеме переменных
- [ ] Тесты (витрины: vitest + rtk query mocks; юнит на serializer/registry)

### Инфраструктура
- [ ] Docker-compose для postgres (порт конфигурируем в `configs/config.yaml`)
- [ ] Переменные степени видимости блока отдельно от данных (пока: пустое значение
      `not_empty` = скрыт)