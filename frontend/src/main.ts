import './style.css'
import { get, submitForm, type MiniResponse } from './api.ts'
import { byId, describeError, headerValue, renderHeaders, renderPreview, statusTone, text } from './ui.ts'

type Probe = {
  label: string
  method: 'GET' | 'POST'
  path: string
}

const probes: Probe[] = [
  { label: 'GET /', method: 'GET', path: '/' },
  { label: 'GET /about.html', method: 'GET', path: '/about.html' },
  { label: 'GET /form.html', method: 'GET', path: '/form.html' },
  { label: 'GET /image.png', method: 'GET', path: '/image.png' },
  { label: 'GET /nofile.html', method: 'GET', path: '/nofile.html' },
  { label: 'POST /', method: 'POST', path: '/' },
]

const app = byId<HTMLDivElement>('app')

app.innerHTML = `
<div class="shell">
  <header class="hero">
    <p class="eyebrow"><span class="dot"></span>Лабораторная работа · HTTP на сокетах</p>
    <h1>HTTP вручную: клиент, сервер и форма</h1>
    <p class="lede">
      Мини-сервер на Go разбирает TCP-поток сам: строка запроса, заголовки и тело по
      <code>Content-Length</code>. Форма ниже отправляет <code>POST /submit</code> и показывает
      настоящий ответ сервера.
    </p>
  </header>

  <main class="layout">
    <section class="card form-card">
      <div class="card-head">
        <h2>Отправить сообщение</h2>
        <span class="tag">POST /submit</span>
      </div>

      <form id="message-form" class="form">
        <label class="field">
          <span>Имя</span>
          <input name="name" placeholder="Анна" autocomplete="off" maxlength="80" required />
        </label>

        <label class="field">
          <span>Сообщение</span>
          <textarea name="message" rows="3" placeholder="Привет из браузера" maxlength="500" required></textarea>
        </label>

        <button type="submit" class="primary">Отправить</button>
      </form>

      <p class="hint" id="form-hint" role="status">
        Сервер экранирует значения перед вставкой в HTML.
      </p>
    </section>

    <section class="card result-card" aria-live="polite">
      <div class="card-head">
        <h2>Ответ сервера</h2>
        <span class="pill" id="result-pill">—</span>
      </div>

      <dl class="facts">
        <div>
          <dt>Время</dt>
          <dd id="fact-time">—</dd>
        </div>
        <div>
          <dt>Размер тела</dt>
          <dd id="fact-size">—</dd>
        </div>
      </dl>

      <div class="preview" id="result-preview">
        <p class="empty">Здесь появится страница, которую собрал сервер.</p>
      </div>

      <details class="headers">
        <summary>Заголовки ответа</summary>
        <div id="result-headers"></div>
      </details>
    </section>

    <section class="card probe-card">
      <div class="card-head">
        <h2>Проверка сервера</h2>
        <span class="tag">GET · POST</span>
      </div>

      <div class="probes" id="probes"></div>
      <ul class="log" id="probe-log"></ul>
    </section>

    <section class="card note-card">
      <h2>Что происходит внутри</h2>

      <ol class="steps">
        <li><strong>Строка запроса.</strong> Клиент пишет метод, путь и версию протокола.</li>
        <li><strong>Заголовки.</strong> <code>Host</code>, <code>Content-Length</code>, <code>Connection: close</code>.</li>
        <li><strong>Пустая строка.</strong> <code>\r\n\r\n</code> отделяет заголовки от тела.</li>
        <li><strong>Тело.</strong> Сервер читает ровно <code>Content-Length</code> байт.</li>
        <li><strong>Ответ.</strong> Статус, заголовки и тело — после этого соединение закрывается.</li>
      </ol>
    </section>
  </main>

  <footer class="footer">
    <span>Go · TCP-сокеты · TypeScript</span>
    <span>Сервер: <code>127.0.0.1:8000</code></span>
  </footer>
</div>
`

const form = byId<HTMLFormElement>('message-form')
const hint = byId<HTMLParagraphElement>('form-hint')
const probeLog = byId<HTMLUListElement>('probe-log')

form.addEventListener('submit', async (event) => {
  event.preventDefault()

  const data = new FormData(form)
  const name = String(data.get('name') ?? '').trim()
  const message = String(data.get('message') ?? '').trim()

  if (!name || !message) {
    hint.textContent = 'Заполните оба поля.'

    return
  }

  hint.textContent = 'Отправляем POST /submit…'

  try {
    const result = await submitForm('/submit', { name, message })
    showResult(result, '/submit')
    hint.textContent = `Готово: ${result.status} ${result.statusText}. Сообщение записано в messages.txt.`
  } catch (error) {
    hint.textContent = `Запрос не удался: ${describeError(error)}. Проверьте, что мини-сервер запущен.`
  }
})

const probeBox = byId<HTMLDivElement>('probes')

for (const probe of probes) {
  const button = document.createElement('button')
  button.type = 'button'
  button.className = 'probe'
  button.textContent = probe.label
  button.addEventListener('click', () => runProbe(probe))
  probeBox.append(button)
}

async function runProbe(probe: Probe): Promise<void> {
  try {
    const result =
      probe.method === 'POST' ? await submitForm(probe.path, {}) : await get(probe.path)

    showResult(result, probe.path)
    appendLog(probe, result)
  } catch (error) {
    appendFailure(probe, describeError(error))
  }
}

function showResult(result: MiniResponse, path: string): void {
  const pill = byId<HTMLSpanElement>('result-pill')
  pill.textContent = `${result.status} ${result.statusText}`
  pill.className = `pill ${statusTone(result.status)}`

  byId<HTMLElement>('fact-time').textContent = `${result.duration} мс`
  byId<HTMLElement>('fact-size').textContent = `${result.bytes} Б`

  renderHeaders(byId<HTMLElement>('result-headers'), result.headers)
  renderPreview(byId<HTMLElement>('result-preview'), result, path)
}

function appendLog(probe: Probe, result: MiniResponse): void {
  const item = document.createElement('li')
  item.className = 'log-item'
  item.addEventListener('click', () => showResult(result, probe.path))

  const pill = text('span', `pill ${statusTone(result.status)}`, String(result.status))
  const meta = text(
    'span',
    'log-meta',
    `${headerValue(result.headers, 'content-type') || 'без типа'} · ${result.bytes} Б`,
  )

  item.append(text('span', 'log-path', `${probe.method} ${probe.path}`), pill, meta)
  probeLog.prepend(item)

  while (probeLog.children.length > 6) {
    probeLog.lastElementChild?.remove()
  }
}

function appendFailure(probe: Probe, reason: string): void {
  const item = document.createElement('li')
  item.className = 'log-item'

  item.append(
    text('span', 'log-path', `${probe.method} ${probe.path}`),
    text('span', 'pill is-error', 'ошибка'),
    text('span', 'log-meta', reason),
  )

  probeLog.prepend(item)
}
