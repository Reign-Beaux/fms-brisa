import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { MovementInput } from './types'
export function useMovements(accountId: string, month: string) { return useQuery({ queryKey: ['account-movements', accountId, month], queryFn: () => api.list(accountId, month), enabled: !!accountId, retry: false }) }
export function useActions(accountId: string) { const client = useQueryClient(); const refresh = async () => { await Promise.all([client.invalidateQueries({ queryKey: ['account-movements', accountId] }), client.invalidateQueries({ queryKey: ['accounts'] })]) }; return { refresh, create: useMutation({ mutationFn: (input: MovementInput) => api.create(accountId, input), onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: MovementInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
