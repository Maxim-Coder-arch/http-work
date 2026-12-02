# HTTP на сокетах: клиент и мини-сервер

Учебная работа: HTTP-клиент и мини-HTTP-сервер на обычных TCP-сокетах. Сервер и клиент написаны на Go, интерфейс — на TypeScript. Ни `net/http`, ни встроенный HTTP-клиент Go не используются: строка запроса, заголовки и границы тела разбираются вручную.

Дополнительное задание — вариант А: обработка `POST` из формы с записью сообщений в файл.

## Структура

```
backend/
  cmd/client/          HTTP-клиент на сокетах (CLI)
  cmd/server/          мини-HTTP-сервер
  internal/httpmsg/    разбор и сборка HTTP-сообщений
  internal/client/     TCP-клиент: запрос, чтение заголовков и тела
  internal/server/     маршрутизация, статика, форма, страницы ошибок
  site/                index.html, about.html, form.html, image.png
frontend/
  src/                 интерфейс: форма, просмотр ответа, проверки сервера
docs/REPORT.md         результаты проверок из задания
```

## Запуск

Сервер:

```bash
cd backend
go run ./cmd/server
```

Откройте http://127.0.0.1:8000/ — страницы из `backend/site`.

Интерфейс (Vite проксирует `/mini` на `127.0.0.1:8000`):

```bash
cd frontend
npm install
npm run dev
```

Откройте http://localhost:5173/.

Клиент:

```bash
cd backend
go run ./cmd/client -path /index.html
go run ./cmd/client -path /image.png
go run ./cmd/client -method POST -path /submit -data "name=Anna&message=Hello"
```

Флаги клиента: `-host`, `-port`, `-path`, `-method`, `-data`.

## Тесты

```bash
cd backend && go test ./...
cd frontend && npm test
```

## Что реализовано

- Разбор запроса: первая строка, заголовки (имена в нижнем регистре), тело по `Content-Length`; конец заголовков — `\r\n\r\n`, чтение кусками через буфер.
- Ответы: `200`, `400`, `404`, `405` с `Allow: GET`, правильные `Content-Type` и `Content-Length`.
- `GET /` отдаёт `index.html`, остальные пути — файлы из `site`; выход за пределы каталога и `%2e%2e` дают `404`.
- `POST /submit` читает тело по `Content-Length`, разбирает форму, экранирует значения и пишет сообщение в `messages.txt`.
- Таймаут соединения 5 секунд: пустые соединения браузера не блокируют однопоточный сервер.
- Лог каждого запроса: `127.0.0.1:52344 GET /index.html -> 200`.
