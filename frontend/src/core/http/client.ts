import axios from 'axios'
import { ApiError } from '../errors/ApiError'

export const http = axios.create({ baseURL: '/api', withCredentials: true, timeout: 15000 })
let onUnauthorized: (() => void) | null = null
export function setOnUnauthorized(callback: (() => void) | null) { onUnauthorized = callback }
const connectionMessage = 'No se pudo conectar con el servidor. Revisa tu conexión e intenta de nuevo.'
const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value)
export function toApiError(error: unknown): ApiError {
  if (axios.isAxiosError(error) && error.response) {
    const { status, data } = error.response
    const body = isRecord(data) && isRecord(data.error) ? data.error : null
    if (body && typeof body.code === 'string' && typeof body.message === 'string') {
      return new ApiError(status, body.code, body.message, isRecord(body.details) ? body.details : null)
    }
    return new ApiError(status, `http_${status}`, [502, 503, 504].includes(status) ? connectionMessage : 'Ocurrió un error al comunicarse con el servidor.', null)
  }
  return new ApiError(0, 'network', connectionMessage, null)
}
http.interceptors.response.use(undefined, (error: unknown) => {
  if (axios.isCancel(error)) return Promise.reject(error)
  const apiError = toApiError(error)
  if (apiError.status === 401) onUnauthorized?.()
  return Promise.reject(apiError)
})
