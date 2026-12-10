import { useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, ConfirmDialog, MonthPicker, Spinner, Table, useToast } from '../../../shared/components/ui'
import { currentMonth, formatDate } from '../../../shared/utils/date'
import { formatMoney } from '../../../shared/utils/money'
import { useList } from '../../accounts/hooks'
import { useActions, useMovements } from '../hooks'
import type { AccountMovement } from '../types'
import { AccountMovementFormDialog } from './AccountMovementFormDialog'
import styles from './AccountMovementsPage.module.scss'
function safe(format: (value: string) => string, value: string) { try { return format(value) } catch { return '—' } }
export function AccountMovementsPage() {
 const { id = '' } = useParams(); const [month, setMonth] = useState(currentMonth()); const accounts = useList(); const account = accounts.data?.find(a => a.id === id); const movements = useMovements(account?.id ?? '', month); const actions = useActions(id); const toast = useToast(); const [editing, setEditing] = useState<AccountMovement | null | undefined>(undefined); const [deleting, setDeleting] = useState<AccountMovement | null>(null); const removing = useRef(false)
 async function remove() { if (!deleting || removing.current) return; removing.current = true; try { await actions.remove.mutateAsync(deleting.id) } catch (error) { if (error instanceof ApiError && error.status === 404) void actions.refresh(); toast.error(error instanceof Error ? error.message : 'Ocurrió un error') } finally { setDeleting(null); removing.current = false } }
 if (accounts.isPending) return <Spinner />
 if (accounts.isError) return <div><p role="alert">{accounts.error.message}</p><Button onClick={() => void accounts.refetch()}>Reintentar</Button></div>
 if (!account) return <section><p>Cuenta no encontrada</p><Link to="/cuentas">Volver a cuentas</Link></section>
 return <section><div className={styles.header}><div><h1>{account.account_type === 'cash' ? 'Caja física' : account.bank_name ?? '—'}</h1>{account.account_type === 'bank' && <p>{account.account_number ?? '—'} · {account.user_name ?? '—'}</p>}<p>Saldo: {safe(formatMoney, movements.data?.balance ?? account.balance)}</p></div><Button onClick={() => setEditing(null)}>Agregar</Button></div><div className={styles.month}><MonthPicker value={month} onChange={setMonth} /></div>
 {movements.isPending ? <Spinner /> : movements.isError ? <div><p role="alert">{movements.error.message}</p><Button onClick={() => void movements.refetch()}>Reintentar</Button></div> : <Table rows={movements.data.items} rowKey={r => r.id} emptyMessage="No hay movimientos en este mes" columns={[
 { key: 'date', header: 'Fecha', render: r => safe(formatDate, r.occurred_at) }, { key: 'type', header: 'Tipo o descripción', render: r => <>{r.movement_type_name ?? r.description ?? '—'}{r.movement_type_name && r.description && <div className={styles.secondary}>{r.description}</div>}</> }, { key: 'service', header: 'Servicio', render: r => r.service_name ?? '—' }, { key: 'card', header: 'TDC', render: r => r.credit_card_name ?? '—' }, { key: 'amount', header: 'Monto', align: 'right', render: r => <span className={Number(r.amount) > 0 ? styles.income : Number(r.amount) < 0 ? styles.expense : undefined}>{safe(formatMoney, r.amount)}</span> }, { key: 'user', header: 'Capturó', render: r => r.created_by_name ?? '—' }, { key: 'actions', header: 'Acciones', render: r => <div className={styles.actions}><Button variant="secondary" aria-label={'Editar movimiento del ' + safe(formatDate, r.occurred_at)} onClick={() => setEditing(r)}>Editar</Button><Button variant="danger" aria-label={'Borrar movimiento del ' + safe(formatDate, r.occurred_at)} onClick={() => setDeleting(r)}>Borrar</Button></div> }
 ]} />}
 {editing !== undefined && <AccountMovementFormDialog account={account} item={editing} close={() => setEditing(undefined)} refresh={actions.refresh} pending={actions.create.isPending || actions.update.isPending} save={input => editing ? actions.update.mutateAsync({ id: editing.id, input }) : actions.create.mutateAsync(input)} />}
 {deleting && <ConfirmDialog open title="Borrar movimiento" message={'¿Borrar el movimiento del ' + safe(formatDate, deleting.occurred_at) + ' por ' + safe(formatMoney, deleting.amount) + '? Esta acción no se puede deshacer.' + (deleting.credit_card_id ? ' También se borrará el pago en la TDC ' + (deleting.credit_card_name ?? '—') + '.' : '')} confirmLabel="Borrar" danger loading={actions.remove.isPending} onConfirm={() => void remove()} onCancel={() => { if (!removing.current) setDeleting(null) }} />}</section>
}
