export type HeaderEntry = [string, string]

export type MiniResponse = {
  status: number
  statusText: string
  headers: HeaderEntry[]
  body: string
  bytes: number
  duration: number
}

const prefix = '/mini'

async function call(path: string, init?: RequestInit): Promise<MiniResponse> {
  const started = performance.now()
  const response = await fetch(prefix + path, init)
  const buffer = await response.arrayBuffer()
  const bytes = new Uint8Array(buffer)

  return {
    status: response.status,
    statusText: response.statusText,
    headers: [...response.headers.entries()],
    body: new TextDecoder('utf-8').decode(bytes),
    bytes: bytes.byteLength,
    duration: Math.round(performance.now() - started),
  }
}

export function get(path: string): Promise<MiniResponse> {
  return call(path)
}

export function submitForm(path: string, fields: Record<string, string>): Promise<MiniResponse> {
  return call(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams(fields).toString(),
  })
}
