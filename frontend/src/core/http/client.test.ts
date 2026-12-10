import axios, { AxiosError, CanceledError, type AxiosAdapter, type InternalAxiosRequestConfig } from 'axios'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { http, setOnUnauthorized, toApiError } from './client'
import { ApiError } from '../errors/ApiError'
const config = {} as InternalAxiosRequestConfig
const responseError = (status: number, data: unknown) => new AxiosError('error', undefined, config, undefined, { status, data, statusText: '', headers: {}, config })
const rejectWith = (error: unknown): AxiosAdapter => () => Promise.reject(error)
afterEach(() => setOnUnauthorized(null))
describe('cliente HTTP', () => {
  it('normaliza errores del backend y cuerpos inválidos', () => {
    expect(toApiError(responseError(400, { error: { code: 'validation', message: 'x', details: { f: 1 } } }))).toMatchObject({ status: 400, code: 'validation', message: 'x', details: { f: 1 } })
    expect(toApiError(responseError(502, '<html>'))).toMatchObject({ status: 502, code: 'http_502', details: null })
    expect(toApiError(responseError(400, { error: { code: 'x', message: 'x', details: [] } })).details).toBeNull()
  })
  it.each([502, 503, 504])('muestra error de conexión para HTTP %i sin cuerpo de API', status => {
    const message = 'No se pudo conectar con el servidor. Revisa tu conexión e intenta de nuevo.'
    for (const body of ['<html>error</html>', null, { error: {} }]) {
      expect(toApiError(responseError(status, body))).toMatchObject({ status, code: `http_${status}`, message })
    }
    expect(toApiError(responseError(status, { error: { code: 'upstream', message: 'Mensaje de API' } }))).toMatchObject({ status, code: 'upstream', message: 'Mensaje de API' })
  })
  it('conserva el mensaje genérico para otros errores HTTP sin cuerpo de API', () => {
    expect(toApiError(responseError(500, 'error')).message).toBe('Ocurrió un error al comunicarse con el servidor.')
  })
  it('normaliza errores de red y timeout', () => {
    for (const error of [new Error('offline'), new AxiosError('timeout', 'ECONNABORTED')]) expect(toApiError(error)).toMatchObject({ status: 0, code: 'network', message: expect.stringContaining('conectar') })
  })
  it('avisa una vez en 401 y funciona sin callback', async () => {
    const callback = vi.fn(); setOnUnauthorized(callback)
    await expect(http.get('/x', { adapter: rejectWith(responseError(401, {})) })).rejects.toBeInstanceOf(ApiError)
    expect(callback).toHaveBeenCalledOnce(); setOnUnauthorized(null)
    await expect(http.get('/x', { adapter: rejectWith(responseError(401, {})) })).rejects.toBeInstanceOf(ApiError)
  })
  it('conserva cancelación y valores predeterminados', async () => {
    const cancel = new CanceledError(); const callback = vi.fn(); setOnUnauthorized(callback)
    await expect(http.get('/x', { adapter: rejectWith(cancel) })).rejects.toBe(cancel)
    expect(axios.isCancel(cancel)).toBe(true); expect(callback).not.toHaveBeenCalled()
    expect(http.defaults).toMatchObject({ baseURL: '/api', withCredentials: true, timeout: 15000 })
  })
})
