import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { Service, ServiceInput } from './types'
export async function list(): Promise<Service[]> { const { data } = await http.get<{ items: Service[] }>('/services'); if (!data || !Array.isArray(data.items)) throw new ApiError(0, 'invalid_response', 'La respuesta de servicios no es válida.', null); return data.items }
export async function create(input: ServiceInput): Promise<Service> { return (await http.post<Service>('/services', input)).data }
export async function update(id: string, input: ServiceInput): Promise<Service> { return (await http.put<Service>(`/services/${id}`, input)).data }
export async function remove(id: string): Promise<void> { await http.delete(`/services/${id}`) }
