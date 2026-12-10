import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { BankInput } from './types'
export function useList() { return useQuery({ queryKey: ['banks'], queryFn: api.list, retry: false }) }
export function useActions() { const client = useQueryClient(); const refresh = () => client.invalidateQueries({ queryKey: ['banks'] }); return { refresh, create: useMutation({ mutationFn: api.create, onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: BankInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
