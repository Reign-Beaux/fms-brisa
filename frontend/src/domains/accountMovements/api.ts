import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { AccountMovement, MovementInput, MovementList } from './types'
export async function list(accountId: string, month: string): Promise<MovementList> { const { data } = await http.get<MovementList>(`/accounts/${encodeURIComponent(accountId)}/movements?month=${encodeURIComponent(month)}`); if (!data || !Array.isArray(data.items) || typeof data.balance !== 'string') throw new ApiError(0, 'invalid_response', 'La respuesta de movimientos no es válida.', null); return data }
export async function create(accountId: string, input: MovementInput) { return (await http.post<AccountMovement>(`/accounts/${encodeURIComponent(accountId)}/movements`, input)).data }
export async function update(id: string, input: MovementInput) { return (await http.put<AccountMovement>(`/account-movements/${encodeURIComponent(id)}`, input)).data }
export async function remove(id: string) { await http.delete(`/account-movements/${encodeURIComponent(id)}`) }
