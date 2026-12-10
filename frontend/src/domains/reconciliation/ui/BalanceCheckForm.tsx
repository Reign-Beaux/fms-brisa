import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Input, useToast } from '../../../shared/components/ui'
import { useCreateBalanceCheck } from '../hooks'
import styles from './ReconciliationPage.module.scss'
const schema = z.object({ amount: z.string().trim().min(1, 'El saldo es obligatorio').regex(/^-?\d{1,12}(\.\d{1,2})?$/, 'Saldo inválido (hasta 2 decimales)') })
type Values = z.infer<typeof schema>
export function BalanceCheckForm({ accountId, name }: { accountId: string; name: string }) {
  const mutation = useCreateBalanceCheck(); const toast = useToast()
  const { control, handleSubmit, reset, setError, formState: { errors } } = useForm<Values>({ resolver: zodResolver(schema), defaultValues: { amount: '' } })
  const submit = handleSubmit(async ({ amount }) => { try { await mutation.mutateAsync({ account_id: accountId, amount }); reset({ amount: '' }); toast.success('Saldo guardado') } catch (error) { if (error instanceof ApiError && error.status === 400 && error.details?.field === 'amount') setError('amount', { message: error.message }); else toast.error(error instanceof Error ? error.message : 'Ocurrió un error') } })
  return <form className={styles.form} onSubmit={submit} noValidate><div><Controller control={control} name="amount" render={({ field }) => <Input aria-label={`Saldo real de ${name}`} aria-invalid={!!errors.amount} {...field} />} />{errors.amount && <p role="alert">{errors.amount.message}</p>}</div><Button type="submit" aria-label={`Guardar saldo de ${name}`} loading={mutation.isPending}>Guardar</Button></form>
}
