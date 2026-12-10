export function formatMoney(amount: string): string {
  if (typeof amount !== 'string' || !/^[+-]?\d+(\.\d+)?$/.test(amount)) throw new Error(`Monto inválido: ${String(amount)}`)
  const negative = amount.startsWith('-'); const [whole, fraction = ''] = amount.replace(/^[+-]/, '').split('.')
  let cents = BigInt(whole) * 100n + BigInt((fraction + '00').slice(0, 2))
  if (fraction.length > 2 && Number(fraction[2]) >= 5) cents += 1n
  const integer = new Intl.NumberFormat('es-MX').format(cents / 100n)
  return `$${negative && cents !== 0n ? '-' : ''}${integer}.${String(cents % 100n).padStart(2, '0')}`
}
