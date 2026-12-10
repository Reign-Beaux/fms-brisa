import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { ServiceInput } from './types'
export function useList() { return useQuery({ queryKey: ['services'], queryFn: api.list, retry: false }) }
export function useActions() { const client = useQueryClient(); const refresh = () => client.invalidateQueries({ queryKey: ['services'] }); return { refresh, create: useMutation({ mutationFn: api.create, onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: ServiceInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
