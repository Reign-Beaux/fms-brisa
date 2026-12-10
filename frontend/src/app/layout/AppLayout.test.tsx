import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ToastProvider } from '../../shared/components/ui'
import { vi } from 'vitest'
vi.mock('../../domains/session/api', () => ({ getSession: vi.fn().mockResolvedValue({ id: '1', name: 'Ana', lastname: 'López' }), listUsers: vi.fn().mockResolvedValue([]), createSession: vi.fn(), deleteSession: vi.fn() }))
import { render, screen, fireEvent } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { expect, it } from 'vitest'
import { routes } from '../router'
it('alterna el menú y lo cierra al elegir un enlace', async () => {
  render(<QueryClientProvider client={new QueryClient()}><ToastProvider><RouterProvider router={createMemoryRouter(routes, { initialEntries: ['/rayado'] })} /></ToastProvider></QueryClientProvider>)
  const button = await screen.findByRole('button', { name: 'Abrir menú' }); expect(button).toHaveAttribute('aria-expanded', 'false'); fireEvent.click(button); expect(button).toHaveAttribute('aria-expanded', 'true')
  for (const name of ['Rayado', 'Cuentas', 'TDC', 'Bancos', 'Servicios', 'Tipos de movimiento', 'Conciliación']) expect(screen.getByRole('link', { name })).toBeInTheDocument()
  fireEvent.click(screen.getByRole('link', { name: 'Cuentas' })); expect(await screen.findByRole('heading', { name: 'Cuentas' })).toBeInTheDocument(); expect(button).toHaveAttribute('aria-expanded', 'false')
})
