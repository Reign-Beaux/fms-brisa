export function formatDate(value: string): string {
  const match = typeof value === 'string' ? /^(\d{4})-(\d{2})-(\d{2})$/.exec(value) : null
  if (!match) throw new Error(`Fecha inválida: ${String(value)}`)
  const year = Number(match[1]), month = Number(match[2]), day = Number(match[3]); const date = new Date(0)
  date.setUTCHours(0, 0, 0, 0); date.setUTCFullYear(year, month - 1, day)
  if (year < 1 || date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) throw new Error(`Fecha inválida: ${value}`)
  return new Intl.DateTimeFormat('es-MX', { day: '2-digit', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(date)
}
export function today(now: Date = new Date()): string { return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Mexico_City', year: 'numeric', month: '2-digit', day: '2-digit' }).format(now) }
export function currentMonth(now: Date = new Date()): string { return today(now).slice(0, 7) }

export function formatDateTime(value: string): string {
  const date = new Date(value)
  if (typeof value !== 'string' || !value.trim() || Number.isNaN(date.getTime())) throw new Error(`Fecha inválida: ${String(value)}`)
  return new Intl.DateTimeFormat('es-MX', { dateStyle: 'short', timeStyle: 'short', timeZone: 'America/Mexico_City' }).format(date)
}
