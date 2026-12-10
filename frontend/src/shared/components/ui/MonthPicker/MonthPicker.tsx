import { Button } from '../Button/Button'
import styles from './MonthPicker.module.scss'
export function MonthPicker({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  const match = /^(\d{4})-(0[1-9]|1[0-2])$/.exec(value)
  if (!match || Number(match[1]) === 0) throw new Error(`Mes inválido: ${value}`)
  const year = Number(match[1]), month = Number(match[2]); const index = year * 12 + month - 1
  const shift = (delta: number) => { const next = index + delta; const y = Math.floor(next / 12); if (y < 1 || y > 9999) throw new Error(`Mes inválido: ${value}`); onChange(`${String(y).padStart(4, '0')}-${String(next % 12 + 1).padStart(2, '0')}`) }
  const date = new Date(0); date.setUTCFullYear(year, month - 1, 1)
  return <div className={styles.picker}><Button variant="secondary" aria-label="Mes anterior" onClick={() => shift(-1)}>‹</Button><span>{new Intl.DateTimeFormat('es-MX', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(date)}</span><Button variant="secondary" aria-label="Mes siguiente" onClick={() => shift(1)}>›</Button></div>
}
