import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { ApiError } from '../../../core/errors/ApiError'
import { http } from '../../../core/http/client'
import { ToastProvider } from '../../../shared/components/ui'
import * as api from '../api'
import type { Reconciliation } from '../types'
import { ReconciliationPage } from './ReconciliationPage'
import styles from './ReconciliationPage.module.scss'
vi.mock('../api', async original => ({ ...(await original<typeof import('../api')>()), get: vi.fn(), createBalanceCheck: vi.fn() }))
const data: Reconciliation = { items: [
  { account_id:'cash', account_type:'cash', bank_name:null, account_number:null, user_name:null, calculated_balance:'100.00', real_balance:'100.00', checked_at:'2026-12-01T18:00:00Z', checked_by_name:'Ana', difference:'-0.00' },
  { account_id:'bank', account_type:'bank', bank_name:'Banco', account_number:'123', user_name:'Luis ☕', calculated_balance:'200.00', real_balance:'150.00', checked_at:'2026-12-01T18:00:00Z', checked_by_name:'Luis', difference:'-50.00' },
  { account_id:'empty', account_type:'bank', bank_name:null, account_number:null, user_name:null, calculated_balance:'0.00', real_balance:null, checked_at:null, checked_by_name:null, difference:null }
], calculated_total:'300.00', real_total:'250.00', difference_total:'-50.00' }
function setup() { return render(<QueryClientProvider client={new QueryClient({ defaultOptions:{ queries:{ retry:false }, mutations:{ retry:false } } })}><ToastProvider><ReconciliationPage /></ToastProvider></QueryClientProvider>) }
beforeEach(() => { vi.resetAllMocks(); vi.mocked(api.get).mockResolvedValue(data); vi.mocked(api.createBalanceCheck).mockResolvedValue({ id:'x', account_id:'cash', amount:'0', checked_at:'2026-12-01T18:00:00Z', created_by:'u', created_by_name:'Ana' }) })
afterEach(() => { cleanup(); vi.restoreAllMocks() })
it('muestra cuentas, capturas, diferencias y totales', async () => {
 setup(); const cash = (await screen.findByText('Caja física')).closest('tr')!; const bank = screen.getByText('Banco · 123 · Luis ☕').closest('tr')!; expect(within(cash).getByText(/Ana/)).toBeInTheDocument(); expect(within(cash).getByText('$0.00')).toHaveClass(styles.equal); expect(within(bank).getByText('$-50.00')).toHaveClass(styles.different); expect(screen.getByText('Sin captura')).toBeInTheDocument(); const total = screen.getByText('Totales').closest('tfoot')!; expect(within(total).getByText('$300.00')).toBeInTheDocument(); expect(within(total).getByText('$250.00')).toBeInTheDocument(); expect(within(total).getByText('$-50.00')).toHaveClass(styles.different)
})
it('guarda el saldo recortado, actualiza, limpia y avisa', async () => {
 setup(); const input = await screen.findByLabelText('Saldo real de Caja física'); fireEvent.change(input,{target:{value:' 1500.50 '}}); fireEvent.click(screen.getByLabelText('Guardar saldo de Caja física')); await waitFor(() => expect(api.createBalanceCheck).toHaveBeenCalledWith({ account_id:'cash', amount:'1500.50' })); await waitFor(() => expect(api.get).toHaveBeenCalledTimes(2)); await waitFor(() => expect(input).toHaveValue('')); expect(screen.getByText('Saldo guardado')).toBeInTheDocument()
})
it('valida vacío y formatos y permite cero y negativos', async () => {
 setup(); const input = await screen.findByLabelText('Saldo real de Caja física'); const button = screen.getByLabelText('Guardar saldo de Caja física'); fireEvent.click(button); expect(await screen.findByText('El saldo es obligatorio')).toBeInTheDocument(); for (const value of ['1.234','abc','1,000']) { fireEvent.change(input,{target:{value}}); fireEvent.click(button); expect(await screen.findByText('Saldo inválido (hasta 2 decimales)')).toBeInTheDocument() } expect(api.createBalanceCheck).not.toHaveBeenCalled();
})
it('muestra error de campo o toast y conserva captura', async () => {
 vi.mocked(api.createBalanceCheck).mockRejectedValueOnce(new ApiError(400,'invalid','Monto rechazado',{field:'amount'})).mockRejectedValueOnce(new ApiError(500,'error','Fallo del servidor',null)); setup(); const input = await screen.findByLabelText('Saldo real de Caja física'); fireEvent.change(input,{target:{value:'5'}}); fireEvent.click(screen.getByLabelText('Guardar saldo de Caja física')); expect(await screen.findByText('Monto rechazado')).toBeInTheDocument(); expect(input).toHaveValue('5'); fireEvent.click(screen.getByLabelText('Guardar saldo de Caja física')); expect(await screen.findByText('Fallo del servidor')).toBeInTheDocument(); expect(input).toHaveValue('5')
})
it('presenta carga, error y reintento', async () => { let reject!: (error: Error) => void; vi.mocked(api.get).mockImplementationOnce(() => new Promise((_, r) => { reject = r })).mockResolvedValue(data); setup(); expect(screen.getByRole('status')).toBeInTheDocument(); reject(new Error('Sin conexión')); expect(await screen.findByRole('alert')).toHaveTextContent('Sin conexión'); fireEvent.click(screen.getByText('Reintentar')); expect(await screen.findByText('Caja física')).toBeInTheDocument() })
it('muestra vacío con totales', async () => { vi.mocked(api.get).mockResolvedValue({ items:[], calculated_total:'0.00', real_total:'0.00', difference_total:'0.00' }); setup(); expect(await screen.findByText('No hay cuentas registradas')).toBeInTheDocument(); expect(within(screen.getByText('Totales').closest('tfoot')!).getAllByText('$0.00')).toHaveLength(3) })
it('rechaza respuesta mal formada', async () => { const actual = await vi.importActual<typeof import('../api')>('../api'); vi.spyOn(http,'get').mockResolvedValue({data:{items:null}}); vi.mocked(api.get).mockImplementation(actual.get); setup(); expect(await screen.findByRole('alert')).toHaveTextContent('La respuesta de conciliación no es válida.') })
it('aísla montos y fechas inválidas', async () => { vi.mocked(api.get).mockResolvedValue({...data, items:[{...data.items[0], calculated_balance:'mal', checked_at:'mal', difference:'mal'},data.items[1]]}); setup(); const cash = (await screen.findByText('Caja física')).closest('tr')!; expect(within(cash).getAllByText('—').length).toBeGreaterThan(0); expect(within(cash).getByText(/— · Ana/)).toBeInTheDocument(); expect(screen.getByText('Banco · 123 · Luis ☕')).toBeInTheDocument() })

it.each(['0', '-5'])('envía saldo válido %s', async value => { setup(); const input = await screen.findByLabelText('Saldo real de Caja física'); fireEvent.change(input, { target: { value } }); fireEvent.click(screen.getByLabelText('Guardar saldo de Caja física')); await waitFor(() => expect(api.createBalanceCheck).toHaveBeenCalledWith({ account_id:'cash', amount:value })) })
it('permite dos capturas sucesivas en la misma fila', async () => {
  setup()
  const input = await screen.findByLabelText('Saldo real de Caja física')
  const button = screen.getByLabelText('Guardar saldo de Caja física')
  fireEvent.change(input, { target: { value: '1500.50' } })
  fireEvent.click(button)
  await screen.findByText('Saldo guardado')
  await waitFor(() => expect(button).toBeEnabled())
  expect(input).toHaveValue('')
  fireEvent.change(input, { target: { value: '100.25' } })
  fireEvent.click(button)
  await waitFor(() => expect(api.createBalanceCheck).toHaveBeenCalledTimes(2))
  expect(api.createBalanceCheck).toHaveBeenLastCalledWith({ account_id: 'cash', amount: '100.25' })
  await waitFor(() => expect(screen.getAllByText('Saldo guardado')).toHaveLength(2))
  expect(input).toHaveValue('')
  expect(screen.queryByText('El saldo es obligatorio')).not.toBeInTheDocument()
})
