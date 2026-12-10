import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { Bank, BankInput } from './types'
export async function list(): Promise<Bank[]> { const { data } = await http.get<{ items: Bank[] }>('/banks'); if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de bancos no es válida.', null); return data.items }
export async function create(input: BankInput): Promise<Bank> { return (await http.post<Bank>('/banks', input)).data }
export async function update(id: string, input: BankInput): Promise<Bank> { return (await http.put<Bank>(`/banks/${id}`, input)).data }
export async function remove(id: string): Promise<void> { await http.delete(`/banks/${id}`) }
