import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { createSession, deleteSession, getSession, listUsers } from './api'
export function useUsers() { return useQuery({ queryKey: ['users'], queryFn: listUsers, retry: false }) }
export function useSession() { return useQuery({ queryKey: ['session'], queryFn: getSession, retry: false }) }
export function useLogin() {
  const client = useQueryClient()
  return useMutation({ mutationFn: createSession, onSuccess: user => client.setQueryData(['session'], user) })
}
export function useLogout() {
  const client = useQueryClient(); const navigate = useNavigate()
  return useMutation({ mutationFn: deleteSession, onSuccess: () => { client.removeQueries({ queryKey: ['session'] }); void navigate('/login', { replace: true }) } })
}
