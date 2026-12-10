import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { CreditCardInput } from './types'
export function useList() { return useQuery({ queryKey: ['credit-cards'], queryFn: api.list, retry: false }) }
export function useActions() { const client = useQueryClient(); const refresh = () => client.invalidateQueries({ queryKey: ['credit-cards'] }); return { refresh, create: useMutation({ mutationFn: api.create, onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: CreditCardInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
