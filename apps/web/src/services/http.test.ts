import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { get, ApiError } from './http'

const server = setupServer(
  http.get('http://localhost/api/v1/pets', () => HttpResponse.json({ data: [{ id: 'p1', name: 'Nala' }] })),
  http.get('http://localhost/api/v1/error', () => HttpResponse.json({ error: 'no encontrado' }, { status: 404 })),
)

beforeAll(() => {
  server.listen()
  const mswFetch = globalThis.fetch
  vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
    const resolved = typeof input === 'string' ? new URL(input, 'http://localhost').toString() : input
    return mswFetch(resolved, init)
  })
})
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('http service con MSW', () => {
  it('parsea respuestas exitosas', async () => {
    const res = await get<{ data: Array<{ id: string; name: string }> }>('/pets')
    expect(res.data[0]?.name).toBe('Nala')
  })

  it('expone ApiError con status y mensaje del backend', async () => {
    await expect(get('/error')).rejects.toMatchObject({ status: 404, message: 'no encontrado' })
    await expect(get('/error')).rejects.toBeInstanceOf(ApiError)
  })
})
