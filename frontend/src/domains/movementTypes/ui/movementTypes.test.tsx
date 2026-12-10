import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { ApiError } from '../../../core/errors/ApiError'
import { ToastProvider } from '../../../shared/components/ui'
import * as api from '../api'
import { MovementTypesPage } from './MovementTypesPage'
vi.mock('../api', () => ({ list: vi.fn(), create: vi.fn(), update: vi.fn(), remove: vi.fn() }))
const normal = { id:'1', name:'Sueldo', applies_to:'account' as const, direction:'income' as const, is_credit_card_payment:false }
const payment = { id:'2', name:'Pago', applies_to:'credit_card' as const, direction:'expense' as const, is_credit_card_payment:true }
function setup() { render(<QueryClientProvider client={new QueryClient({defaultOptions:{queries:{retry:false}}})}><ToastProvider><MovementTypesPage /></ToastProvider></QueryClientProvider>) }
beforeEach(() => { vi.resetAllMocks(); vi.mocked(api.list).mockResolvedValue([normal,payment]); vi.mocked(api.create).mockResolvedValue(normal); vi.mocked(api.update).mockResolvedValue(normal); vi.mocked(api.remove).mockResolvedValue() })
afterEach(cleanup)
it('traduce filas y filtra por destino', async () => { setup(); expect(await screen.findByText('Pago a TDC')).toBeInTheDocument(); expect(screen.getByText('Ingreso')).toBeInTheDocument(); expect(screen.getByText('Egreso')).toBeInTheDocument(); const filter=screen.getByLabelText('Aplica a'); fireEvent.change(filter,{target:{value:'account'}}); await waitFor(() => expect(api.list).toHaveBeenCalledWith('account')); fireEvent.change(filter,{target:{value:'credit_card'}}); await waitFor(() => expect(api.list).toHaveBeenCalledWith('credit_card')); fireEvent.change(filter,{target:{value:''}}); expect(api.list).toHaveBeenCalledWith('') })
it('valida y crea con datos recortados', async () => { setup(); await screen.findByText('Sueldo'); fireEvent.click(screen.getByRole('button',{name:'Agregar'})); const dialog=screen.getByRole('dialog'); fireEvent.change(within(dialog).getByLabelText('Nombre'),{target:{value:'  Nómina  '}}); fireEvent.click(within(dialog).getByRole('button',{name:'Guardar'})); expect(await screen.findByText('Selecciona a qué aplica')).toBeInTheDocument(); expect(screen.getByText('Selecciona la dirección')).toBeInTheDocument(); fireEvent.change(within(dialog).getByLabelText('Aplica a'),{target:{value:'account'}}); fireEvent.change(within(dialog).getByLabelText('Dirección'),{target:{value:'income'}}); fireEvent.click(within(dialog).getByRole('button',{name:'Guardar'})); await waitFor(() => expect(api.create).toHaveBeenCalledWith({name:'Nómina',applies_to:'account',direction:'income'},expect.anything())) })
it('protege pago y conserva sus valores', async () => { setup(); await screen.findByText('Pago a TDC'); expect(screen.queryByRole('button',{name:'Borrar Pago'})).not.toBeInTheDocument(); fireEvent.click(screen.getByRole('button',{name:'Editar Pago'})); const dialog=screen.getByRole('dialog'); expect(within(dialog).getByLabelText('Aplica a')).toBeDisabled(); expect(within(dialog).getByLabelText('Dirección')).toBeDisabled(); fireEvent.change(within(dialog).getByLabelText('Nombre'),{target:{value:'Pago nuevo'}}); fireEvent.click(within(dialog).getByRole('button',{name:'Guardar'})); await waitFor(() => expect(api.update).toHaveBeenCalledWith('2',{name:'Pago nuevo',applies_to:'credit_card',direction:'expense'})) })
it('edita normal y muestra errores de edición y borrado', async () => { vi.mocked(api.update).mockRejectedValueOnce(new ApiError(409,'conflict','El tipo ya tiene movimientos',null)).mockResolvedValue(normal); vi.mocked(api.remove).mockRejectedValueOnce(new ApiError(409,'conflict','El tipo está en uso',null)).mockResolvedValue(); setup(); await screen.findByText('Sueldo'); fireEvent.click(screen.getByRole('button',{name:'Editar Sueldo'})); const dialog=screen.getByRole('dialog'); fireEvent.change(within(dialog).getByLabelText('Dirección'),{target:{value:'expense'}}); fireEvent.click(within(dialog).getByRole('button',{name:'Guardar'})); expect(await screen.findByText('El tipo ya tiene movimientos')).toBeInTheDocument(); fireEvent.click(within(dialog).getByRole('button',{name:'Guardar'})); await waitFor(() => expect(api.update).toHaveBeenCalledWith('1',{name:'Sueldo',applies_to:'account',direction:'expense'})); await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument()); fireEvent.click(screen.getByRole('button',{name:'Borrar Sueldo'})); fireEvent.click(within(screen.getByRole('dialog')).getByRole('button',{name:'Borrar'})); expect(await screen.findByText('El tipo está en uso')).toBeInTheDocument(); fireEvent.click(screen.getByRole('button',{name:'Borrar Sueldo'})); fireEvent.click(within(screen.getByRole('dialog')).getByRole('button',{name:'Borrar'})); await waitFor(() => expect(api.remove).toHaveBeenCalledTimes(2)) })

it('bloquea envíos simultáneos y permite reintentar tras un error', async () => {
 let rejectSave!: (error: Error) => void
 vi.mocked(api.create).mockReturnValueOnce(new Promise((_, reject) => { rejectSave = reject }))
 setup(); await screen.findByText('Sueldo')
 fireEvent.click(screen.getByRole('button', { name: 'Agregar' }))
 const dialog = screen.getByRole('dialog')
 fireEvent.change(within(dialog).getByLabelText('Nombre'), { target: { value: 'Nuevo' } })
 fireEvent.change(within(dialog).getByLabelText('Aplica a'), {target:{value:'account'}}); fireEvent.change(within(dialog).getByLabelText('Dirección'), {target:{value:'income'}});
 const form = within(dialog).getByRole('button', { name: 'Guardar' }).closest('form')!
 act(() => { fireEvent.submit(form); fireEvent.submit(form) })
 await waitFor(() => expect(api.create).toHaveBeenCalledTimes(1))
 await act(async () => rejectSave(new Error('Error temporal')))
 expect(await screen.findByText('Error temporal')).toBeInTheDocument()
 fireEvent.submit(form)
 await waitFor(() => expect(api.create).toHaveBeenCalledTimes(2))
})
it('bloquea confirmaciones repetidas mientras se borra', async () => {
 let finish!: () => void
 vi.mocked(api.remove).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
 setup(); await screen.findByText('Sueldo')
 fireEvent.click(screen.getByRole('button', { name: 'Borrar Sueldo' }))
 const dialog = screen.getByRole('dialog'); const button = within(dialog).getByRole('button', { name: 'Borrar' })
 act(() => { fireEvent.click(button); fireEvent.click(button); fireEvent.click(within(dialog).getByRole('button', { name: 'Cancelar' })) })
 await waitFor(() => expect(api.remove).toHaveBeenCalledTimes(1))
 expect(screen.getByRole('dialog')).toBeInTheDocument()
 await act(async () => finish())
 await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
})
