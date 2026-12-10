import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { User } from './types'

export async function listUsers(): Promise<User[]> {
  const { data } = await http.get<{ items: User[] }>('/users')
  if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de usuarios no es válida.', null)
  return data.items
}
export async function createSession(userId: string): Promise<User> { return (await http.post<User>('/session', { user_id: userId })).data }
export async function getSession(): Promise<User> { return (await http.get<User>('/session')).data }
export async function deleteSession(): Promise<void> { await http.delete('/session') }
