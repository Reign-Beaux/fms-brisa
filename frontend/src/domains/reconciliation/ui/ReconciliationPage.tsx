import { Button, Spinner, Table } from '../../../shared/components/ui'
import { formatDateTime } from '../../../shared/utils/date'
import { formatMoney } from '../../../shared/utils/money'
import { useReconciliation } from '../hooks'
import type { ReconciliationItem } from '../types'
import { BalanceCheckForm } from './BalanceCheckForm'
import styles from './ReconciliationPage.module.scss'
function safe(format: (value: string) => string, value: string | null) { try { return value === null ? '—' : format(value) } catch { return '—' } }
function differenceClass(value: string | null) { if (value === null || safe(formatMoney, value) === '—') return undefined; return Number(value) === 0 ? styles.equal : styles.different }
function accountName(row: ReconciliationItem) { return row.account_type === 'cash' ? 'Caja física' : `${row.bank_name ?? '—'} · ${row.account_number ?? '—'} · ${row.user_name ?? '—'}` }
export function ReconciliationPage() {
  const query = useReconciliation()
  return <section><h1>Conciliación</h1>{query.isPending ? <Spinner /> : query.isError ? <div><p role="alert">{query.error.message}</p><Button onClick={() => void query.refetch()}>Reintentar</Button></div> : <Table rows={query.data.items} rowKey={row => row.account_id} emptyMessage="No hay cuentas registradas" footer={<tr><td data-label="Cuenta"><strong>Totales</strong></td><td data-label="Saldo calculado"><strong>{safe(formatMoney, query.data.calculated_total)}</strong></td><td data-label="Saldo real"><strong>{safe(formatMoney, query.data.real_total)}</strong></td><td data-label="Diferencia"><strong className={differenceClass(query.data.difference_total)}>{safe(formatMoney, query.data.difference_total)}</strong></td><td /></tr>} columns={[
    { key: 'account', header: 'Cuenta', render: row => accountName(row) },
    { key: 'calculated', header: 'Saldo calculado', render: row => safe(formatMoney, row.calculated_balance) },
    { key: 'real', header: 'Saldo real', render: row => <div>{safe(formatMoney, row.real_balance)}<div>{row.real_balance === null ? 'Sin captura' : `${safe(formatDateTime, row.checked_at)} · ${row.checked_by_name ?? '—'}`}</div></div> },
    { key: 'difference', header: 'Diferencia', render: row => <span className={differenceClass(row.difference)}>{safe(formatMoney, row.difference)}</span> },
    { key: 'capture', header: 'Capturar', render: row => <BalanceCheckForm accountId={row.account_id} name={accountName(row)} /> }
  ]} />}</section>
}
