import { useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, ConfirmDialog, MonthPicker, Spinner, Table, useToast } from '../../../shared/components/ui'
import { currentMonth, formatDate } from '../../../shared/utils/date'
import { formatMoney } from '../../../shared/utils/money'
import { useCreditCards } from '../../creditCards'
import { useActions, useMovements } from '../hooks'
import type { CreditCardMovement } from '../types'
import { CreditCardMovementFormDialog } from './CreditCardMovementFormDialog'
import styles from './CreditCardMovementsPage.module.scss'
function safe(format: (value: string) => string, value: string) { try { return format(value) } catch { return '—' } }
export function CreditCardMovementsPage() {
 const { id = '' } = useParams(); const [month, setMonth] = useState(currentMonth()); const cards = useCreditCards(); const card = cards.data?.find(c => c.id === id); const movements = useMovements(card?.id ?? '', month); const actions = useActions(id); const toast = useToast(); const [editing, setEditing] = useState<CreditCardMovement | null | undefined>(undefined); const [deleting, setDeleting] = useState<CreditCardMovement | null>(null); const removing = useRef(false)
 async function remove() { if (!deleting || removing.current) return; removing.current = true; try { await actions.remove.mutateAsync(deleting.id) } catch (error) { if (error instanceof ApiError && error.status === 404) void actions.refresh(); toast.error(error instanceof Error ? error.message : 'Ocurrió un error') } finally { setDeleting(null); removing.current = false } }
 if (cards.isPending) return <Spinner />
 if (cards.isError) return <div><p role="alert">{cards.error.message}</p><Button onClick={() => void cards.refetch()}>Reintentar</Button></div>
 if (!card) return <section><p>TDC no encontrada</p><Link to="/tdc">Volver a TDC</Link></section>
 return <section><div className={styles.header}><div><h1>{card.name}</h1><p>{card.bank_name ?? '—'} · {card.user_name ?? '—'}</p><p>Cargos del mes: {safe(formatMoney, movements.data?.charges_total ?? '0.00')}</p><p>Pagos del mes: {safe(formatMoney, movements.data?.payments_total ?? '0.00')}</p></div><Button onClick={() => setEditing(null)}>Agregar</Button></div><div className={styles.month}><MonthPicker value={month} onChange={setMonth} /></div>
 {movements.isPending ? <Spinner /> : movements.isError ? <div><p role="alert">{movements.error.message}</p><Button onClick={() => void movements.refetch()}>Reintentar</Button></div> : <Table rows={movements.data.items} rowKey={r => r.id} emptyMessage="No hay movimientos en este mes" columns={[
 { key: 'date', header: 'Fecha', render: r => safe(formatDate, r.occurred_at) }, { key: 'type', header: 'Tipo', render: r => r.movement_type_name ?? '—' }, { key: 'service', header: 'Servicio', render: r => r.service_name ?? '—' }, { key: 'description', header: 'Descripción', render: r => r.description ?? '—' }, { key: 'amount', header: 'Monto', align: 'right', render: r => <span className={Number(r.amount) > 0 ? styles.income : Number(r.amount) < 0 ? styles.expense : undefined}>{safe(formatMoney, r.amount)}</span> }, { key: 'user', header: 'Capturó', render: r => r.created_by_name ?? '—' }, { key: 'actions', header: 'Acciones', render: r => r.account_movement_id !== null ? 'Pago desde cuenta' : <div className={styles.actions}><Button variant="secondary" aria-label={'Editar movimiento del ' + safe(formatDate, r.occurred_at)} onClick={() => setEditing(r)}>Editar</Button><Button variant="danger" aria-label={'Borrar movimiento del ' + safe(formatDate, r.occurred_at)} onClick={() => setDeleting(r)}>Borrar</Button></div> }
 ]} />}
 {editing !== undefined && <CreditCardMovementFormDialog item={editing} close={() => setEditing(undefined)} refresh={actions.refresh} pending={actions.create.isPending || actions.update.isPending} save={input => editing ? actions.update.mutateAsync({ id: editing.id, input }) : actions.create.mutateAsync(input)} />}
 {deleting && <ConfirmDialog open title="Borrar movimiento" message={'¿Borrar el movimiento del ' + safe(formatDate, deleting.occurred_at) + ' por ' + safe(formatMoney, deleting.amount) + '? Esta acción no se puede deshacer.'} confirmLabel="Borrar" danger loading={actions.remove.isPending} onConfirm={() => void remove()} onCancel={() => { if (!removing.current) setDeleting(null) }} />}</section>
}
