import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../core/errors/ApiError'
import { ToastProvider } from '../../../shared/components/ui'
import { routes } from '../../../app/router'
import * as api from '../api'
vi.mock('../api', () => ({ listUsers: vi.fn(), createSession: vi.fn(), getSession: vi.fn(), deleteSession: vi.fn() }))
const users = [{ id: '1', name: 'Ána', lastname: 'Peña' }, { id: '2', name: 'Ána', lastname: 'Peña' }]
function setup(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><ToastProvider><RouterProvider router={router} /></ToastProvider></QueryClientProvider>)
  return router
}
beforeEach(() => { vi.resetAllMocks(); vi.mocked(api.listUsers).mockResolvedValue(users); vi.mocked(api.getSession).mockResolvedValue(users[0]); vi.mocked(api.createSession).mockResolvedValue(users[1]); vi.mocked(api.deleteSession).mockResolvedValue() })
afterEach(cleanup)
describe('sesión', () => {
  it('lista en orden y entra con el id elegido', async () => {
    const router = setup('/login'); const select = await screen.findByRole('combobox', { name: 'Usuario' }); await screen.findAllByRole('option', { name: 'Ána Peña' })
    expect(within(select).getAllByRole('option').map(x => x.getAttribute('value'))).toEqual(['', '1', '2'])
    expect(screen.getByRole('button', { name: 'Entrar' })).toBeDisabled(); fireEvent.change(select, { target: { value: '2' } }); fireEvent.click(screen.getByRole('button', { name: 'Entrar' }))
    await waitFor(() => expect(api.createSession).toHaveBeenCalledWith('2', expect.anything())); await waitFor(() => expect(router.state.location.pathname).toBe('/rayado'))
  })
  it('muestra lista vacía', async () => { vi.mocked(api.listUsers).mockResolvedValue([]); setup('/login'); expect(await screen.findByText('No hay usuarios registrados')).toBeInTheDocument(); expect(screen.getByRole('button', { name: 'Entrar' })).toBeDisabled() })
  it('muestra error y reintenta la lista', async () => { vi.mocked(api.listUsers).mockRejectedValueOnce(new Error('Sin conexión')).mockResolvedValue(users); setup('/login'); expect(await screen.findByRole('alert')).toHaveTextContent('Sin conexión'); fireEvent.click(screen.getByRole('button', { name: 'Reintentar' })); expect(await screen.findAllByRole('option', { name: 'Ána Peña' })).toHaveLength(2) })
  it('conserva login ante usuario borrado', async () => { vi.mocked(api.createSession).mockRejectedValue(new ApiError(404, 'not_found', 'Usuario no encontrado', null)); const router = setup('/login'); await screen.findAllByRole('option', { name: 'Ána Peña' }); fireEvent.change(screen.getByRole('combobox'), { target: { value: '1' } }); fireEvent.click(screen.getByRole('button', { name: 'Entrar' })); expect(await screen.findByRole('alert')).toHaveTextContent('Usuario no encontrado'); expect(router.state.location.pathname).toBe('/login') })
  it('redirige al recibir 401', async () => { vi.mocked(api.getSession).mockRejectedValue(new ApiError(401, 'unauthorized', 'Selecciona un usuario', null)); const router = setup('/rayado'); await screen.findByRole('heading', { name: 'Iniciar sesión' }); expect(router.state.location.pathname).toBe('/login') })
  it('muestra error de guardia y reintenta', async () => { vi.mocked(api.getSession).mockRejectedValueOnce(new ApiError(500, 'error', 'Error del servidor', null)).mockResolvedValue(users[0]); setup('/rayado'); expect(await screen.findByRole('alert')).toHaveTextContent('Error del servidor'); fireEvent.click(screen.getByRole('button', { name: 'Reintentar' })); expect(await screen.findByRole('heading', { name: 'Rayado' })).toBeInTheDocument() })
  it('muestra usuario y permite cambiarlo', async () => { const router = setup('/rayado'); expect(await screen.findByText('Ána Peña')).toBeInTheDocument(); fireEvent.click(screen.getByRole('button', { name: 'Cambiar usuario' })); await waitFor(() => expect(api.deleteSession).toHaveBeenCalled()); await waitFor(() => expect(router.state.location.pathname).toBe('/login')) })
  it('muestra toast si falla cambiar usuario', async () => { vi.mocked(api.deleteSession).mockRejectedValue(new Error('No se pudo salir')); const router = setup('/rayado'); fireEvent.click(await screen.findByRole('button', { name: 'Cambiar usuario' })); expect(await screen.findByRole('alert')).toHaveTextContent('No se pudo salir'); expect(router.state.location.pathname).toBe('/rayado') })
})
