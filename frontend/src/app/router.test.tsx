import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ToastProvider } from '../shared/components/ui'
import { vi } from 'vitest'
vi.mock('../domains/session/api', () => ({ getSession: vi.fn().mockResolvedValue({ id: '1', name: 'Ana', lastname: 'López' }), listUsers: vi.fn().mockResolvedValue([]), createSession: vi.fn(), deleteSession: vi.fn() }))
import { render, screen, cleanup } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import { routes } from './router'
afterEach(cleanup)
describe('rutas', () => {
  it.each([['/login', 'Iniciar sesión'], ['/', 'Rayado'], ['/rayado', 'Rayado'], ['/cuentas', 'Cuentas'], ['/cuentas/42', 'Detalle de cuenta'], ['/tdc', 'TDC'], ['/tdc/42', 'Detalle de TDC'], ['/catalogos/bancos', 'Bancos'], ['/catalogos/servicios', 'Servicios'], ['/catalogos/tipos-de-movimiento', 'Tipos de movimiento'], ['/conciliacion', 'Conciliación'], ['/desconocida', 'Página no encontrada']])('%s muestra %s', async (path, title) => { render(<QueryClientProvider client={new QueryClient()}><ToastProvider><RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} /></ToastProvider></QueryClientProvider>); expect(await screen.findByRole('heading', { name: title })).toBeInTheDocument(); if (path === '/login') expect(screen.queryByRole('navigation')).not.toBeInTheDocument() })
  it('muestra el identificador decodificado', async () => { render(<QueryClientProvider client={new QueryClient()}><ToastProvider><RouterProvider router={createMemoryRouter(routes, { initialEntries: ['/cuentas/%20%C3%A1'] })} /></ToastProvider></QueryClientProvider>); expect(await screen.findByText('á')).toBeInTheDocument() })
})
