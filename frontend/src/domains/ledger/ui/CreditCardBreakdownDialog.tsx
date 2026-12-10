import { useMovements } from '../../creditCardMovements'
import { Button, Dialog, Spinner } from '../../../shared/components/ui'
import { formatDate } from '../../../shared/utils/date'
import { formatMoney } from '../../../shared/utils/money'
import type { LedgerCreditCard } from '../types'
import styles from './LedgerPage.module.scss'

function safe(format: (value: string) => string, value: string) { try { return format(value) } catch { return '—' } }
function amountClass(value: string) { return Number(value) > 0 ? styles.income : Number(value) < 0 ? styles.expense : undefined }

export function CreditCardBreakdownDialog({ card, month, close }: { card: LedgerCreditCard; month: string; close: () => void }) {
  const movements = useMovements(card.credit_card_id, month)
  return <Dialog open title={`${card.name} · ${month}`} onClose={close}>
    {movements.isPending ? <Spinner /> : movements.isError ? <div><p role="alert">{movements.error.message}</p><Button onClick={() => void movements.refetch()}>Reintentar</Button></div> : <>
      <p>Cargos: {safe(formatMoney, movements.data.charges_total)} · Pagos: {safe(formatMoney, movements.data.payments_total)}</p>
      {movements.data.items.length === 0 ? <p>No hay movimientos en este mes</p> : <ul className={styles.list}>{movements.data.items.map(item => <li key={item.id}>
        <div><strong>{safe(formatDate, item.occurred_at)}</strong><p>{item.movement_type_name ?? '—'}</p>{item.service_name && <p>{item.service_name}</p>}{item.description && <p>{item.description}</p>}<p>Capturó: {item.created_by_name}</p>{item.account_movement_id !== null && <p>Pago desde cuenta</p>}</div><strong className={amountClass(item.amount)}>{safe(formatMoney, item.amount)}</strong>
      </li>)}</ul>}
    </>}
    <Button onClick={close}>Cerrar</Button>
  </Dialog>
}
