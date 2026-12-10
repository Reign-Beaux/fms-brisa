import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { Account, AccountInput } from './types'
export async function list(): Promise<Account[]> { const { data } = await http.get<{items: Account[]}>('/accounts'); if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de cuentas no es válida.', null); return data.items }
export async function create(input: AccountInput): Promise<Account> { return (await http.post<Account>('/accounts', input)).data }
export async function update(id: string, input: AccountInput): Promise<Account> { return (await http.put<Account>(`/accounts/${id}`, input)).data }
export async function remove(id: string): Promise<void> { await http.delete(`/accounts/${id}`) }
