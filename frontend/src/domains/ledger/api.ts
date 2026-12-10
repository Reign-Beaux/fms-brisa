import { http } from '../../core/http/client'
import { ApiError } from '../../core/errors/ApiError'
import type { Ledger } from './types'

export async function get(month: string): Promise<Ledger> {
  const { data } = await http.get<Ledger>(`/ledger?month=${encodeURIComponent(month)}`)
  if (!data || !Array.isArray(data.days) || !Array.isArray(data.credit_cards) || typeof data.income_total !== 'string' || typeof data.expense_total !== 'string' || typeof data.net_total !== 'string') throw new ApiError(0, 'invalid_response', 'La respuesta del rayado no es válida.', null)
  return data
}
