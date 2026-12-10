import { afterEach, expect, it, vi } from 'vitest'
import { http } from '../../core/http/client'
import { listUsers } from './api'
afterEach(() => vi.restoreAllMocks())
it.each([{}, { items: null }, { items: {} }])('rechaza una lista inválida: %o', async data => {
  vi.spyOn(http, 'get').mockResolvedValue({ data })
  await expect(listUsers()).rejects.toThrow('La respuesta de usuarios no es válida.')
})
