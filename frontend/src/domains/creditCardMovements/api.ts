import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { CreditCardMovement, MovementInput, MovementList } from './types'
export async function list(cardId: string, month: string): Promise<MovementList> { const { data } = await http.get<MovementList>(`/credit-cards/${encodeURIComponent(cardId)}/movements?month=${encodeURIComponent(month)}`); if (!data || !Array.isArray(data.items) || typeof data.charges_total !== 'string' || typeof data.payments_total !== 'string') throw new ApiError(0, 'invalid_response', 'La respuesta de movimientos no es válida.', null); return data }
export async function create(cardId: string, input: MovementInput) { return (await http.post<CreditCardMovement>(`/credit-cards/${encodeURIComponent(cardId)}/movements`, input)).data }
export async function update(id: string, input: MovementInput) { return (await http.put<CreditCardMovement>(`/credit-card-movements/${encodeURIComponent(id)}`, input)).data }
export async function remove(id: string) { await http.delete(`/credit-card-movements/${encodeURIComponent(id)}`) }
