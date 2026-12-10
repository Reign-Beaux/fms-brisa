import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { ApiError } from '../../../core/errors/ApiError'
import { ToastProvider } from '../../../shared/components/ui'
import * as api from '../api'
import { ServicesPage } from './ServicesPage'
vi.mock('../api', () => ({ list: vi.fn(), create: vi.fn(), update: vi.fn(), remove: vi.fn() }))
const row = { id: '1', name: 'BBVA' }
function setup() { render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><ToastProvider><ServicesPage /></ToastProvider></QueryClientProvider>) }
beforeEach(() => { vi.resetAllMocks(); vi.mocked(api.list).mockResolvedValue([row]); vi.mocked(api.create).mockResolvedValue(row); vi.mocked(api.update).mockResolvedValue(row); vi.mocked(api.remove).mockResolvedValue() })
afterEach(cleanup)
it('muestra carga, orden y vacío', async () => { let done!: (rows: typeof row[]) => void; vi.mocked(api.list).mockReturnValue(new Promise(resolve => { done = resolve })); setup(); expect(screen.getByRole('status')).toBeInTheDocument(); done([row, {id:'2',name:'Otro'}]); expect(await screen.findByText('BBVA')).toBeInTheDocument(); expect(screen.getAllByRole('row').slice(1).map(r => within(r).getAllByRole('cell')[0].textContent)).toEqual(['BBVA','Otro']); cleanup(); vi.mocked(api.list).mockResolvedValue([]); setup(); expect(await screen.findByText('No hay servicios registrados')).toBeInTheDocument() })
it('muestra error y reintenta', async () => { vi.mocked(api.list).mockRejectedValueOnce(new Error('Sin conexión')); setup(); expect(await screen.findByRole('alert')).toHaveTextContent('Sin conexión'); fireEvent.click(screen.getByRole('button', {name:'Reintentar'})); expect(await screen.findByText('BBVA')).toBeInTheDocument() })
it('valida, recorta, crea y actualiza la lista', async () => { setup(); await screen.findByText('BBVA'); fireEvent.click(screen.getByRole('button',{name:'Agregar'})); expect(screen.getByRole('dialog')).toHaveTextContent('Agregar servicio'); fireEvent.click(screen.getByRole('button',{name:'Guardar'})); expect(await screen.findByText('El nombre es obligatorio')).toBeInTheDocument(); fireEvent.change(screen.getByLabelText('Nombre'),{target:{value:'   '}}); await act(async () => { fireEvent.click(screen.getByRole('button',{name:'Guardar'})) }); expect(api.create).not.toHaveBeenCalled(); fireEvent.change(screen.getByLabelText('Nombre'),{target:{value:'  BBVA  '}}); fireEvent.click(screen.getByRole('button',{name:'Guardar'})); await waitFor(() => expect(api.create).toHaveBeenCalledWith({name:'BBVA'}, expect.anything())); await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument()); expect(api.list).toHaveBeenCalledTimes(2) })
it('edita y confirma o cancela borrar', async () => { setup(); await screen.findByText('BBVA'); fireEvent.click(screen.getByRole('button',{name:'Editar BBVA'})); expect(screen.getByLabelText('Nombre')).toHaveValue('BBVA'); fireEvent.change(screen.getByLabelText('Nombre'),{target:{value:'Nuevo'}}); fireEvent.click(screen.getByRole('button',{name:'Guardar'})); await waitFor(() => expect(api.update).toHaveBeenCalledWith('1',{name:'Nuevo'})); await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument()); fireEvent.click(screen.getByRole('button',{name:'Borrar BBVA'})); fireEvent.click(screen.getByRole('button',{name:'Cancelar'})); expect(api.remove).not.toHaveBeenCalled(); fireEvent.click(screen.getByRole('button',{name:'Borrar BBVA'})); fireEvent.click(within(screen.getByRole('dialog')).getByRole('button',{name:'Borrar'})); await waitFor(() => expect(api.remove).toHaveBeenCalledWith('1',expect.anything())); await waitFor(() => expect(api.list).toHaveBeenCalledTimes(3)) })
it('muestra errores de validación y conflicto en diálogo y toast', async () => { vi.mocked(api.create).mockRejectedValueOnce(new ApiError(400,'invalid','Nombre incorrecto',{field:'name'})).mockRejectedValueOnce(new ApiError(409,'conflict','Ya existe un servicio con ese nombre',null)); vi.mocked(api.remove).mockRejectedValue(new ApiError(409,'conflict','El servicio está en uso',null)); setup(); await screen.findByText('BBVA'); fireEvent.click(screen.getByRole('button',{name:'Agregar'})); fireEvent.change(screen.getByLabelText('Nombre'),{target:{value:'Otro'}}); fireEvent.click(screen.getByRole('button',{name:'Guardar'})); expect(await screen.findByText('Nombre incorrecto')).toBeInTheDocument(); fireEvent.click(screen.getByRole('button',{name:'Guardar'})); expect(await screen.findByText('Ya existe un servicio con ese nombre')).toBeInTheDocument(); fireEvent.click(screen.getByRole('button',{name:'Cancelar'})); fireEvent.click(screen.getByRole('button',{name:'Borrar BBVA'})); fireEvent.click(within(screen.getByRole('dialog')).getByRole('button',{name:'Borrar'})); expect(await screen.findByText('El servicio está en uso')).toBeInTheDocument() })

it('bloquea envíos simultáneos y permite reintentar tras un error', async () => {
 let rejectSave!: (error: Error) => void
 vi.mocked(api.create).mockReturnValueOnce(new Promise((_, reject) => { rejectSave = reject }))
 setup(); await screen.findByText('BBVA')
 fireEvent.click(screen.getByRole('button', { name: 'Agregar' }))
 const dialog = screen.getByRole('dialog')
 fireEvent.change(within(dialog).getByLabelText('Nombre'), { target: { value: 'Nuevo' } })
 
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
 setup(); await screen.findByText('BBVA')
 fireEvent.click(screen.getByRole('button', { name: 'Borrar BBVA' }))
 const dialog = screen.getByRole('dialog'); const button = within(dialog).getByRole('button', { name: 'Borrar' })
 act(() => { fireEvent.click(button); fireEvent.click(button); fireEvent.click(within(dialog).getByRole('button', { name: 'Cancelar' })) })
 await waitFor(() => expect(api.remove).toHaveBeenCalledTimes(1))
 expect(screen.getByRole('dialog')).toBeInTheDocument()
 await act(async () => finish())
 await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
})
