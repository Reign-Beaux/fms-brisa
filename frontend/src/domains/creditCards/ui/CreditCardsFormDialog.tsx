import { useEffect, useRef, type FormEvent } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Dialog, FormField, Input, Select } from '../../../shared/components/ui'
import { useBanks } from '../../banks'
import type { CreditCard, CreditCardInput } from '../types'
import styles from './CreditCardsPage.module.scss'
const schema = z.object({ bank_id: z.string().min(1, 'Selecciona un banco'), name: z.string().trim().min(1, 'El nombre es obligatorio') })
export function CreditCardsFormDialog({ item, save, close, refresh, pending }: { item: CreditCard | null; save: (input: CreditCardInput) => Promise<unknown>; close: () => void; refresh: () => Promise<unknown>; pending: boolean }) {
 const banks = useBanks(); const submitting = useRef(false)
 const { register, handleSubmit, setError, setValue, getValues, formState: { errors } } = useForm<CreditCardInput>({ resolver: zodResolver(schema), defaultValues: { bank_id: item?.bank_id ?? '', name: item?.name ?? '' } })
 useEffect(() => { if (banks.isSuccess) setValue('bank_id', getValues('bank_id')) }, [banks.isSuccess, banks.data, setValue, getValues])
 const submit = handleSubmit(async input => { try { await save(input); close() } catch (error) { if (error instanceof ApiError && error.status === 404) void refresh(); if (error instanceof ApiError && error.status === 400 && (error.details?.field === 'bank_id' || error.details?.field === 'name')) setError(error.details.field, { message: error.message }); else setError('root', { message: error instanceof Error ? error.message : 'Ocurrió un error' }) } })
 const guardedSubmit = async (event: FormEvent<HTMLFormElement>) => { event.preventDefault(); if (submitting.current) return; submitting.current = true; try { await submit(event) } finally { submitting.current = false } }
 const cancel = () => { if (!submitting.current) close() }
 return <Dialog open title={item ? 'Editar TDC' : 'Agregar TDC'} onClose={cancel}><form onSubmit={guardedSubmit}><FormField label="Banco" htmlFor="creditCards-bank" error={errors.bank_id?.message}><Select id="creditCards-bank" {...register('bank_id')} aria-invalid={!!errors.bank_id} aria-describedby={errors.bank_id ? 'creditCards-bank-error' : undefined} disabled={!banks.isSuccess || banks.data.length === 0} placeholder="Selecciona un banco" options={(banks.data ?? []).map(bank => ({ value: bank.id, label: bank.name }))} /></FormField>{banks.isError && <p role="alert">{banks.error.message}</p>}{banks.isSuccess && banks.data.length === 0 && <p>No hay bancos registrados. Agrega uno en Catálogos &gt; Bancos.</p>}<FormField label="Nombre" htmlFor="creditCards-value" error={errors.name?.message}><Input id="creditCards-value" {...register('name')} aria-invalid={!!errors.name} aria-describedby={errors.name ? 'creditCards-value-error' : undefined} /></FormField>{errors.root && <p role="alert">{errors.root.message}</p>}<div className={styles.actions}><Button variant="secondary" disabled={pending} onClick={cancel}>Cancelar</Button><Button type="submit" loading={pending} disabled={!banks.isSuccess || banks.data.length === 0}>Guardar</Button></div></form></Dialog>
}
