import type { HeaderEntry, MiniResponse } from './api.ts'

export function byId<T extends HTMLElement>(id: string): T {
  const element = document.getElementById(id)

  if (!element) {
    throw new Error(`Element #${id} is missing`)
  }

  return element as T
}

export function statusTone(status: number): string {
  if (status >= 500) {
    return 'is-error'
  }
  if (status >= 400) {
    return 'is-warning'
  }

  return 'is-success'
}

export function headerValue(headers: HeaderEntry[], name: string): string {
  const wanted = name.toLowerCase()
  const entry = headers.find(([key]) => key.toLowerCase() === wanted)

  return entry?.[1] ?? ''
}

export function renderHeaders(container: HTMLElement, headers: HeaderEntry[]): void {
  container.replaceChildren()

  if (headers.length === 0) {
    container.append(text('p', 'empty', 'Заголовков нет.'))
    return
  }

  const list = document.createElement('dl')
  list.className = 'header-list'

  for (const [name, value] of headers) {
    const row = document.createElement('div')
    row.append(text('dt', '', name), text('dd', '', value))
    list.append(row)
  }

  container.append(list)
}

export function renderPreview(container: HTMLElement, result: MiniResponse, path: string): void {
  container.replaceChildren()

  const type = headerValue(result.headers, 'content-type')

  if (type.startsWith('text/html')) {
    const frame = document.createElement('iframe')
    frame.className = 'frame'
    frame.title = 'Страница, собранная сервером'
    frame.setAttribute('sandbox', '')
    frame.srcdoc = result.body
    container.append(frame)

    return
  }

  if (type.startsWith('image/')) {
    const image = document.createElement('img')
    image.className = 'image'
    image.alt = path
    image.src = `/mini${path}`
    container.append(image)

    return
  }

  container.append(text('pre', 'text', result.body.slice(0, 600) || '(пустое тело)'))
}

export function text<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className: string,
  content: string,
): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag)
  element.className = className
  element.textContent = content

  return element
}

export function describeError(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
