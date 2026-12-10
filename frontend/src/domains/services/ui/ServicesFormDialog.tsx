import { useRef, type FormEvent } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Dialog, FormField, Input } from '../../../shared/components/ui'
import type { Service, ServiceInput } from '../types'
import styles from './ServicesPage.module.scss'
const schema = z.object({ name: z.string().trim().min(1, 'El nombre es obligatorio') })
export function ServicesFormDialog({ item, save, close, refresh, pending }: { item: Service | null; save: (input: ServiceInput) => Promise<unknown>; close: () => void; refresh: () => Promise<unknown>; pending: boolean }) {
 const submitting = useRef(false)
 const { register, handleSubmit, setError, formState: { errors } } = useForm<ServiceInput>({ resolver: zodResolver(schema), defaultValues: { name: item?.name ?? '' } })
 const submit = handleSubmit(async input => { try { await save(input); close() } catch (error) { if (error instanceof ApiError && error.status === 404) void refresh(); if (error instanceof ApiError && error.status === 400 && error.details?.field === 'name') setError('name', { message: error.message }); else setError('root', { message: error instanceof Error ? error.message : 'Ocurrió un error' }) } })
 const guardedSubmit = async (event: FormEvent<HTMLFormElement>) => {
  event.preventDefault()
  if (submitting.current) return
  submitting.current = true
  try { await submit(event) } finally { submitting.current = false }
 }
 const cancel = () => { if (!submitting.current) close() }
 return <Dialog open title={item ? 'Editar servicio' : 'Agregar servicio'} onClose={cancel}><form onSubmit={guardedSubmit}><FormField label="Nombre" htmlFor="services-name" error={errors.name?.message}><Input id="services-name" {...register('name')} aria-invalid={!!errors.name} aria-describedby={errors.name ? 'services-name-error' : undefined} /></FormField>{errors.root && <p role="alert">{errors.root.message}</p>}<div className={styles.actions}><Button variant="secondary" disabled={pending} onClick={cancel}>Cancelar</Button><Button type="submit" loading={pending}>Guardar</Button></div></form></Dialog>
}
