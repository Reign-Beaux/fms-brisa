import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { http } from '../../../core/http/client'
import * as api from '../api'
import * as cardApi from '../../creditCardMovements/api'
import type { Ledger } from '../types'
import { LedgerPage } from './LedgerPage'

vi.mock('../api', async importOriginal => ({ ...(await importOriginal<typeof import('../api')>()), get: vi.fn() }))
vi.mock('../../creditCardMovements/api', () => ({ list: vi.fn() }))
const data: Ledger = { month: '2026-12', income_total: '200.00', expense_total: '50.00', net_total: '150.00', days: [{ date: '2026-12-01', income_total: '200.00', expense_total: '50.00', movements: [
  { id:'1', account_id:'a', account_type:'cash', bank_name:null, account_number:null, account_user_name:null, amount:'200.00', movement_type_name:'Ingreso', service_name:null, description:null, credit_card_name:null, created_by_name:'Ana' },
  { id:'2', account_id:'b', account_type:'bank', bank_name:'Banco', account_number:'123', account_user_name:'Luis', amount:'-50.00', movement_type_name:null, service_name:null, description:'Café ☕', credit_card_name:null, created_by_name:'Luis' }
] }], credit_cards: [{ credit_card_id:'c', name:'Visa', bank_name:'Banco', user_name:'Ana', charges_total:'50.00' }] }
function setup() { render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><LedgerPage /></QueryClientProvider>) }
beforeEach(() => { vi.resetAllMocks(); vi.setSystemTime(new Date('2026-12-10T18:00:00Z')); vi.mocked(api.get).mockResolvedValue(data) })
afterEach(() => { cleanup(); vi.useRealTimers(); vi.restoreAllMocks() })
it('muestra el mes, movimientos y totales, y cambia de mes', async () => {
  setup(); expect(await screen.findByText('Caja física')).toBeInTheDocument(); expect(api.get).toHaveBeenCalledWith('2026-12')
  for (const text of ['Banco · Luis', 'Café ☕', 'Capturó: Ana', 'Subtotal: Entradas $200.00 · Salidas $50.00', 'Visa']) expect(screen.getByText(text)).toBeInTheDocument()
  expect(screen.getByText('$150.00')).toBeInTheDocument(); expect(screen.getByText('$-50.00')).toBeInTheDocument()
  fireEvent.click(screen.getByLabelText('Mes siguiente')); await waitFor(() => expect(api.get).toHaveBeenCalledWith('2027-01'))
  fireEvent.click(screen.getByLabelText('Mes anterior')); expect(await screen.findByText('Caja física')).toBeInTheDocument()
})
it('muestra el mes vacío', async () => { vi.mocked(api.get).mockResolvedValue({ ...data, days: [], credit_cards: [], income_total:'0.00', expense_total:'0.00', net_total:'0.00' }); setup(); expect(await screen.findByText('No hay movimientos en este mes')).toBeInTheDocument(); expect(screen.getByText('No hay tarjetas registradas')).toBeInTheDocument(); expect(screen.getAllByText('$0.00')).toHaveLength(3) })
it('abre el desglose y lo cierra', async () => {
  vi.mocked(cardApi.list).mockResolvedValue({ charges_total:'50.00', payments_total:'20.00', items:[{ id:'m', credit_card_id:'c', amount:'-50.00', occurred_at:'2026-12-01', movement_type_id:'t', movement_type_name:'Compra', service_id:null, service_name:'Tienda', description:'Pan', created_by:'u', created_by_name:'Ana', account_movement_id:'a' }] })
  setup(); fireEvent.click(await screen.findByRole('button', { name:/Visa/ })); const dialog = screen.getByRole('dialog'); expect(await within(dialog).findByText('Compra')).toBeInTheDocument(); expect(cardApi.list).toHaveBeenCalledWith('c','2026-12'); expect(within(dialog).getByText('Cargos: $50.00 · Pagos: $20.00')).toBeInTheDocument(); expect(within(dialog).getByText('Pago desde cuenta')).toBeInTheDocument(); fireEvent.click(within(dialog).getByText('Cerrar')); expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})
it('permite recuperar errores en página y desglose', async () => {
  vi.mocked(api.get).mockRejectedValueOnce(new Error('Error de rayado')).mockResolvedValue(data); vi.mocked(cardApi.list).mockRejectedValueOnce(new Error('Error de tarjeta')).mockResolvedValue({items:[], charges_total:'0.00', payments_total:'0.00'})
  setup(); expect(await screen.findByRole('alert')).toHaveTextContent('Error de rayado'); fireEvent.click(screen.getByText('Reintentar')); fireEvent.click(await screen.findByRole('button',{name:/Visa/})); const dialog = screen.getByRole('dialog'); expect(await within(dialog).findByRole('alert')).toHaveTextContent('Error de tarjeta'); fireEvent.click(within(dialog).getByText('Reintentar')); expect(await within(dialog).findByText('No hay movimientos en este mes')).toBeInTheDocument()
})
it('rechaza respuesta mal formada y la muestra en la página', async () => {
  const actual = await vi.importActual<typeof import('../api')>('../api'); vi.spyOn(http, 'get').mockResolvedValue({ data: { days: null } }); vi.mocked(api.get).mockImplementation(actual.get)
  setup(); expect(await screen.findByRole('alert')).toHaveTextContent('La respuesta del rayado no es válida.')
})
it('muestra valores inválidos sin ocultar los demás datos', async () => {
  vi.mocked(api.get).mockResolvedValue({ ...data, net_total:'-150.50', days:[{...data.days[0], date:'mal', movements:[{...data.days[0].movements[0], amount:'mal'}]}] }); setup(); expect(await screen.findByText('$-150.50')).toBeInTheDocument(); expect(screen.getAllByText('—')).toHaveLength(2); expect(screen.getByText('Caja física')).toBeInTheDocument()
})
