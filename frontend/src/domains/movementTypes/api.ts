import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { MovementType, MovementTypeInput } from './types'
export async function list(appliesTo = ''): Promise<MovementType[]> { const { data } = await http.get<{items: MovementType[]}>('/movement-types', appliesTo ? { params: { applies_to: appliesTo } } : undefined); if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de tipos de movimiento no es válida.', null); return data.items }
export async function create(input: MovementTypeInput): Promise<MovementType> { return (await http.post<MovementType>('/movement-types', input)).data }
export async function update(id: string, input: MovementTypeInput): Promise<MovementType> { return (await http.put<MovementType>(`/movement-types/${id}`, input)).data }
export async function remove(id: string): Promise<void> { await http.delete(`/movement-types/${id}`) }
