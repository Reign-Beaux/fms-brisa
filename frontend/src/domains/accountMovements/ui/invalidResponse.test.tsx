import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, expect, it, vi } from 'vitest'
import { ApiError } from '../../../core/errors/ApiError'
import { http } from '../../../core/http/client'
import { ToastProvider } from '../../../shared/components/ui'
import * as accounts from '../../accounts/api'
import { list } from '../api'
import { AccountMovementsPage } from './AccountMovementsPage'

vi.mock('../../accounts/api', () => ({ list: vi.fn() }))
afterEach(() => { cleanup(); vi.restoreAllMocks() })

it('muestra el error invalid_response y permite reintentar una respuesta mal formada', async () => {
  vi.mocked(accounts.list).mockResolvedValue([{ id: '1', account_type: 'bank', user_id: 'u', user_name: 'Ana', bank_id: 'b', bank_name: 'Banco', account_number: '123', balance: '10.00' }])
  const get = vi.spyOn(http, 'get').mockResolvedValue({ data: { items: null, balance: '10.00' } })
  await expect(list('1', '2026-12')).rejects.toMatchObject({ name: 'ApiError', code: 'invalid_response', message: 'La respuesta de movimientos no es válida.' } satisfies Partial<ApiError>)

  render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MemoryRouter initialEntries={['/cuentas/1']}><ToastProvider><Routes><Route path="/cuentas/:id" element={<AccountMovementsPage />} /></Routes></ToastProvider></MemoryRouter></QueryClientProvider>)
  expect(await screen.findByRole('alert')).toHaveTextContent('La respuesta de movimientos no es válida.')
  expect(screen.getByRole('heading', { name: 'Banco' })).toBeInTheDocument()
  get.mockResolvedValue({ data: { items: [], balance: '10.00' } })
  fireEvent.click(screen.getByRole('button', { name: 'Reintentar' }))
  expect(await screen.findByText('No hay movimientos en este mes')).toBeInTheDocument()
})
