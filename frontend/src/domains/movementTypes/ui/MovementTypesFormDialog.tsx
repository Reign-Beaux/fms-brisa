import { useRef, type FormEvent } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Dialog, FormField, Input, Select } from '../../../shared/components/ui'
import type { MovementType, MovementTypeInput } from '../types'
import styles from './MovementTypesPage.module.scss'
const schema = z.object({ name: z.string().trim().min(1, 'El nombre es obligatorio'), applies_to: z.enum(['account', 'credit_card'], { error: 'Selecciona a qué aplica' }), direction: z.enum(['income', 'expense'], { error: 'Selecciona la dirección' }) })
export function MovementTypesFormDialog({ item, save, close, refresh, pending }: { item: MovementType | null; save: (input: MovementTypeInput) => Promise<unknown>; close: () => void; refresh: () => Promise<unknown>; pending: boolean }) {
 const submitting = useRef(false)
 const { register, handleSubmit, setError, formState: { errors } } = useForm<MovementTypeInput>({ resolver: zodResolver(schema), defaultValues: { name: item?.name ?? '', applies_to: item?.applies_to ?? ('' as MovementTypeInput['applies_to']), direction: item?.direction ?? ('' as MovementTypeInput['direction']) } })
 const submit = handleSubmit(async values => { const input = item?.is_credit_card_payment ? { ...values, applies_to: item.applies_to, direction: item.direction } : values; try { await save(input); close() } catch (error) { if (error instanceof ApiError && error.status === 404) void refresh(); const field = error instanceof ApiError && error.status === 400 ? error.details?.field : null; if (error instanceof ApiError && (field === 'name' || field === 'applies_to' || field === 'direction')) setError(field, { message: error.message }); else setError('root', { message: error instanceof Error ? error.message : 'Ocurrió un error' }) } })
 const guardedSubmit = async (event: FormEvent<HTMLFormElement>) => {
  event.preventDefault()
  if (submitting.current) return
  submitting.current = true
  try { await submit(event) } finally { submitting.current = false }
 }
 const cancel = () => { if (!submitting.current) close() }
 return <Dialog open title={item ? 'Editar tipo de movimiento' : 'Agregar tipo de movimiento'} onClose={cancel}><form onSubmit={guardedSubmit}>
 <FormField label="Nombre" htmlFor="movement-name" error={errors.name?.message}><Input id="movement-name" {...register('name')} aria-invalid={!!errors.name} aria-describedby={errors.name ? 'movement-name-error' : undefined} /></FormField>
 <FormField label="Aplica a" htmlFor="movement-applies" error={errors.applies_to?.message}><Select id="movement-applies" {...register('applies_to')} disabled={item?.is_credit_card_payment} aria-invalid={!!errors.applies_to} aria-describedby={errors.applies_to ? 'movement-applies-error' : undefined} placeholder="Selecciona" options={[{value:'account',label:'Cuenta'},{value:'credit_card',label:'TDC'}]} /></FormField>
 <FormField label="Dirección" htmlFor="movement-direction" error={errors.direction?.message}><Select id="movement-direction" {...register('direction')} disabled={item?.is_credit_card_payment} aria-invalid={!!errors.direction} aria-describedby={errors.direction ? 'movement-direction-error' : undefined} placeholder="Selecciona" options={[{value:'income',label:'Ingreso'},{value:'expense',label:'Egreso'}]} /></FormField>
 {errors.root && <p role="alert">{errors.root.message}</p>}<div className={styles.actions}><Button variant="secondary" disabled={pending} onClick={cancel}>Cancelar</Button><Button type="submit" loading={pending}>Guardar</Button></div></form></Dialog>
}
