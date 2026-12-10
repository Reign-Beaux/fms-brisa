import { useState } from 'react'
import { Button, MonthPicker, Spinner } from '../../../shared/components/ui'
import { currentMonth, formatDate } from '../../../shared/utils/date'
import { formatMoney } from '../../../shared/utils/money'
import { useLedger } from '../hooks'
import type { LedgerCreditCard } from '../types'
import { CreditCardBreakdownDialog } from './CreditCardBreakdownDialog'
import styles from './LedgerPage.module.scss'

function safe(format: (value: string) => string, value: string) { try { return format(value) } catch { return '—' } }
function amountClass(value: string) { return Number(value) > 0 ? styles.income : Number(value) < 0 ? styles.expense : undefined }
export function LedgerPage() {
  const [month, setMonth] = useState(currentMonth())
  const [card, setCard] = useState<LedgerCreditCard | null>(null)
  const ledger = useLedger(month)
  return <section className={styles.page}>
    <h1>Rayado</h1>
    <MonthPicker value={month} onChange={setMonth} />
    {ledger.isPending ? <Spinner /> : ledger.isError ? <div><p role="alert">{ledger.error.message}</p><Button onClick={() => void ledger.refetch()}>Reintentar</Button></div> : <>
      <div className={styles.summary}>
        <div>Entradas <strong>{safe(formatMoney, ledger.data.income_total)}</strong></div>
        <div>Salidas <strong>{safe(formatMoney, ledger.data.expense_total)}</strong></div>
        <div>Diferencia <strong className={amountClass(ledger.data.net_total)}>{safe(formatMoney, ledger.data.net_total)}</strong></div>
      </div>
      {ledger.data.days.length === 0 ? <p>No hay movimientos en este mes</p> : ledger.data.days.map(day => <section className={styles.day} key={day.date}>
        <h2>{safe(formatDate, day.date)}</h2>
        <p>Subtotal: Entradas {safe(formatMoney, day.income_total)} · Salidas {safe(formatMoney, day.expense_total)}</p>
        <ul className={styles.list}>{day.movements.map(movement => <li key={movement.id}>
          <div><strong>{movement.account_type === 'cash' ? 'Caja física' : `${movement.bank_name ?? '—'} · ${movement.account_user_name ?? '—'}`}</strong><p>{movement.movement_type_name ?? movement.description ?? '—'}</p>{movement.movement_type_name && movement.description && <p>{movement.description}</p>}<p>Capturó: {movement.created_by_name}</p></div>
          <strong className={amountClass(movement.amount)}>{safe(formatMoney, movement.amount)}</strong>
        </li>)}</ul>
      </section>)}
      <section><h2>Tarjetas</h2>{ledger.data.credit_cards.length === 0 ? <p>No hay tarjetas registradas</p> : <div className={styles.cards}>{ledger.data.credit_cards.map(item => <button type="button" className={styles.card} key={item.credit_card_id} onClick={() => setCard(item)}><strong>{item.name}</strong><span>{item.bank_name} · {item.user_name}</span><span>{safe(formatMoney, item.charges_total)}</span></button>)}</div>}</section>
    </>}
    {card && <CreditCardBreakdownDialog card={card} month={month} close={() => setCard(null)} />}
  </section>
}
