import { useQuery } from '@tanstack/react-query'
import * as api from './api'
export function useLedger(month: string) { return useQuery({ queryKey: ['ledger', month], queryFn: () => api.get(month), retry: false }) }
