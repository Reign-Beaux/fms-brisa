import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './api'
import type { MovementTypeInput } from './types'
export function useList(appliesTo: string) { return useQuery({ queryKey: ['movement-types', appliesTo], queryFn: () => api.list(appliesTo), retry: false }) }
export function useActions() { const client = useQueryClient(); const refresh = () => client.invalidateQueries({ queryKey: ['movement-types'] }); return { refresh, create: useMutation({ mutationFn: api.create, onSuccess: refresh }), update: useMutation({ mutationFn: ({ id, input }: { id: string; input: MovementTypeInput }) => api.update(id, input), onSuccess: refresh }), remove: useMutation({ mutationFn: api.remove, onSuccess: refresh }) } }
