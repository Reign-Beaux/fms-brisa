import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { MovementInput } from './types'
export function useMovements(cardId: string, month: string) { return useQuery({ queryKey: ['credit-card-movements', cardId, month], queryFn: () => api.list(cardId, month), enabled: !!cardId, retry: false }) }
export function useActions(cardId: string) { const client = useQueryClient(); const refresh = () => client.invalidateQueries({ queryKey: ['credit-card-movements', cardId] }); return { refresh, create: useMutation({ mutationFn: (input: MovementInput) => api.create(cardId, input), onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: MovementInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
