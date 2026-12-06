# Агенты

Команды запуска, проверок и первого входа описаны в [README](README.md#команды).

## Устройство

- `tools/sdkgen/main.tsp` — точка входа HTTP-контракта TypeSpec.
- `api/` — HTTP-сервер на Go. Перед прослушиванием порта процесс проверяет соединение с PostgreSQL и завершается с ошибкой, если база недоступна.
- `web/` — Vite, React, TypeScript, shadcn/ui. nginx отдаёт сборку и проксирует `/api/` на API.
- `compose.yaml` поднимает PostgreSQL, API и nginx. Порт базы наружу не публикуется. `compose.check.yaml` открывает её только на `127.0.0.1:54329` для `go test`.
- После изменения контракта запустите `mise run generate` и добавьте OpenAPI, типы и функции SDK в тот же коммит. Страницы вызывают API через сгенерированный SDK.

## Коммиты

Сообщения коммитов — [Conventional Commits](https://www.conventionalcommits.org/). Первая строка: `type: subject` или `type(scope): subject`. Типы: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`, `ci`, `build`. Хук `commit-msg` отклоняет другие сообщения.

## Agent skills

Скиллы Мэтта Покока установлены для Codex в `.agents/skills/`. Для обсуждения используйте `wayfinder`, для записи спецификации — `to-spec`, для разбивки на тикеты — `to-tickets`, для реализации согласованной спецификации — `implement-spec`.

### Трекер

Карты решений, спецификации и тикеты ведём в GitHub Issues этого репозитория. [Адрес и правила работы с трекером](docs/agents/issue-tracker.md).

### Метки

Для разбора задач используем пять стандартных меток набора. [Названия и значения меток](docs/agents/triage-labels.md).

### Документы предметной области

Общий словарь хранится в `GLOSSARY.md`, архитектурные решения — в `docs/adr/`. [Правила чтения и обновления](docs/agents/domain.md).
