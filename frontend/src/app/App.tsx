import { useEffect } from 'react'
import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider } from 'react-router-dom'
import { setOnUnauthorized } from '../core/http/client'
import { ToastProvider } from '../shared/components/ui'
import { queryClient } from './queryClient'
import { router } from './router'
export default function App() {
  useEffect(() => { setOnUnauthorized(() => { void router.navigate('/login') }); return () => setOnUnauthorized(null) }, [])
  return <QueryClientProvider client={queryClient}><ToastProvider><RouterProvider router={router} /></ToastProvider></QueryClientProvider>
}
