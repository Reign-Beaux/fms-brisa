import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { CreditCard, CreditCardInput } from './types'
export async function list(): Promise<CreditCard[]> { const { data } = await http.get<{items: CreditCard[]}>('/credit-cards'); if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de TDC no es válida.', null); return data.items }
export async function create(input: CreditCardInput): Promise<CreditCard> { return (await http.post<CreditCard>('/credit-cards', input)).data }
export async function update(id: string, input: CreditCardInput): Promise<CreditCard> { return (await http.put<CreditCard>(`/credit-cards/${id}`, input)).data }
export async function remove(id: string): Promise<void> { await http.delete(`/credit-cards/${id}`) }
