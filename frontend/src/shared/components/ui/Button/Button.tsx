import type { ButtonHTMLAttributes } from 'react'
import { Spinner } from '../Spinner/Spinner'
import styles from './Button.module.scss'
type Props = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'secondary' | 'danger'; loading?: boolean }
export function Button({ variant = 'primary', loading = false, disabled, type = 'button', className, children, ...props }: Props) {
  return <button {...props} type={type} disabled={disabled || loading} aria-busy={loading || undefined} className={[styles.button, styles[variant], className].filter(Boolean).join(' ')}>{loading && <Spinner />}{children}</button>
}
