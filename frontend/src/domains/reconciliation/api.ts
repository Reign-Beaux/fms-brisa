import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { Reconciliation, BalanceCheck, BalanceCheckInput } from './types'
export async function get(): Promise<Reconciliation> {
  const { data } = await http.get<Reconciliation>('/reconciliation')
  if (!data || !Array.isArray(data.items) || typeof data.calculated_total !== 'string' || typeof data.real_total !== 'string' || typeof data.difference_total !== 'string') throw new ApiError(0, 'invalid_response', 'La respuesta de conciliación no es válida.', null)
  return data
}
export async function createBalanceCheck(input: BalanceCheckInput): Promise<BalanceCheck> { return (await http.post<BalanceCheck>('/balance-checks', input)).data }
