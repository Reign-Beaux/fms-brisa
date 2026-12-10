import { useEffect, useRef, type FormEvent } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Dialog, FormField, Input, Select, Textarea } from '../../../shared/components/ui'
import { today } from '../../../shared/utils/date'
import { useMovementTypes } from '../../movementTypes'
import { useServices } from '../../services'
import type { CreditCardMovement, MovementInput } from '../types'
import styles from './CreditCardMovementsPage.module.scss'
type Values = { occurred_at: string; amount: string; movement_type_id: string; service_id: string; description: string }
type Props = { item: CreditCardMovement | null; save: (input: MovementInput) => Promise<unknown>; close: () => void; refresh: () => Promise<unknown>; pending: boolean }
const schema = z.object({ occurred_at: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, 'La fecha es obligatoria'), amount: z.string().trim().min(1, 'El monto es obligatorio').regex(/^\d{1,12}(\.\d{1,2})?$/, 'Monto inválido (hasta 2 decimales)').refine(v => !/^0+(\.0+)?$/.test(v), 'El monto debe ser mayor que 0'), movement_type_id: z.string().min(1, 'Selecciona un tipo'), service_id: z.string(), description: z.string() })
export function CreditCardMovementFormDialog({ item, save, close, refresh, pending }: Props) {
 const types = useMovementTypes('credit_card'); const services = useServices(); const submitting = useRef(false)
 const { register, handleSubmit, control, setError, setValue, getValues, formState: { errors } } = useForm<Values>({ resolver: zodResolver(schema), defaultValues: { occurred_at: item?.occurred_at ?? today(), amount: item?.amount.replace(/^-/, '') ?? '', movement_type_id: item?.movement_type_id ?? '', service_id: item?.service_id ?? '', description: item?.description ?? '' } })
 const typeId = useWatch({ control, name: 'movement_type_id' }); const selected = types.data?.find(t => t.id === typeId)
 useEffect(() => { if (types.isSuccess) setValue('movement_type_id', getValues('movement_type_id')); if (services.isSuccess) setValue('service_id', getValues('service_id')) }, [types.isSuccess, types.data, services.isSuccess, services.data, setValue, getValues])
 const submit = handleSubmit(async v => { const input: MovementInput = { amount: (selected?.direction === 'expense' ? '-' : '') + v.amount.trim(), occurred_at: v.occurred_at, movement_type_id: v.movement_type_id, service_id: v.service_id || null, description: v.description.trim() || null }; try { await save(input); close() } catch (error) { if (error instanceof ApiError && error.status === 404) void refresh(); const field = error instanceof ApiError && error.status === 400 ? error.details?.field : null; if (typeof field === 'string' && ['amount', 'occurred_at', 'movement_type_id', 'service_id', 'description'].includes(field)) setError(field as keyof Values, { message: (error as ApiError).message }); else setError('root', { message: error instanceof Error ? error.message : 'Ocurrió un error' }) } })
 const guarded = async (e: FormEvent<HTMLFormElement>) => { e.preventDefault(); if (submitting.current) return; submitting.current = true; try { await submit(e) } finally { submitting.current = false } }; const cancel = () => { if (!submitting.current) close() }
 return <Dialog open title={item ? 'Editar movimiento' : 'Agregar movimiento'} onClose={cancel}><form onSubmit={guarded}>
 <FormField label="Fecha" htmlFor="movement-date" error={errors.occurred_at?.message}><Input id="movement-date" type="date" {...register('occurred_at')} /></FormField>
 <FormField label="Tipo" htmlFor="movement-type" error={errors.movement_type_id?.message}><Select id="movement-type" {...register('movement_type_id')} disabled={!types.isSuccess} placeholder="Selecciona un tipo" options={(types.data ?? []).map(t => ({ value: t.id, label: t.name }))} /></FormField>{types.isError && <p role="alert">{types.error.message}</p>}{types.isSuccess && !types.data.length && <p>No hay tipos de movimiento para TDC. Agrega uno en Catálogos &gt; Tipos de movimiento.</p>}
 <FormField label="Monto" htmlFor="movement-amount" error={errors.amount?.message}><Input id="movement-amount" {...register('amount')} /></FormField>
 <FormField label="Servicio" htmlFor="movement-service" error={errors.service_id?.message}><Select id="movement-service" {...register('service_id')} disabled={!services.isSuccess} placeholder="Sin servicio" options={(services.data ?? []).map(s => ({ value: s.id, label: s.name }))} /></FormField>{services.isError && <p role="alert">{services.error.message}</p>}
 <FormField label="Descripción" htmlFor="movement-description" error={errors.description?.message}><Textarea id="movement-description" {...register('description')} /></FormField>{errors.root && <p role="alert">{errors.root.message}</p>}<div className={styles.actions}><Button variant="secondary" disabled={pending} onClick={cancel}>Cancelar</Button><Button type="submit" loading={pending} disabled={!types.isSuccess || !types.data.length}>Guardar</Button></div></form></Dialog>
}
