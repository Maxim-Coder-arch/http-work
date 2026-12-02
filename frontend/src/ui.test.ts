import { describe, expect, it } from 'vitest'
import { describeError, headerValue, statusTone } from './ui.ts'

describe('statusTone', () => {
  it('marks 2xx responses as success', () => {
    expect(statusTone(200)).toBe('is-success')
  })

  it('marks 4xx responses as warning', () => {
    expect(statusTone(404)).toBe('is-warning')
    expect(statusTone(405)).toBe('is-warning')
  })

  it('marks 5xx responses as error', () => {
    expect(statusTone(500)).toBe('is-error')
  })
})

describe('headerValue', () => {
  const headers: [string, string][] = [
    ['content-type', 'text/html; charset=utf-8'],
    ['content-length', '267'],
  ]

  it('finds a header case-insensitively', () => {
    expect(headerValue(headers, 'Content-Type')).toBe('text/html; charset=utf-8')
    expect(headerValue(headers, 'CONTENT-LENGTH')).toBe('267')
  })

  it('returns an empty string for a missing header', () => {
    expect(headerValue(headers, 'allow')).toBe('')
  })
})

describe('describeError', () => {
  it('keeps the message of an Error', () => {
    expect(describeError(new Error('boom'))).toBe('boom')
  })

  it('stringifies unknown values', () => {
    expect(describeError('oops')).toBe('oops')
  })
})
