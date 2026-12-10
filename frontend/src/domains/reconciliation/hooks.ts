import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { BalanceCheckInput } from './types'
export function useReconciliation() { return useQuery({ queryKey: ['reconciliation'], queryFn: api.get, retry: false }) }
export function useCreateBalanceCheck() { const client = useQueryClient(); return useMutation({ mutationFn: (input: BalanceCheckInput) => api.createBalanceCheck(input), onSuccess: () => client.invalidateQueries({ queryKey: ['reconciliation'] }) }) }
