import { forwardRef, type SelectHTMLAttributes } from 'react'
import styles from './Select.module.scss'
type Props = SelectHTMLAttributes<HTMLSelectElement> & { options: { value: string; label: string }[]; placeholder?: string }
export const Select = forwardRef<HTMLSelectElement, Props>(function Select({ options, placeholder, className, ...props }, ref) { return <select {...props} ref={ref} className={[styles.select, className].filter(Boolean).join(' ')}>{placeholder && <option value="">{placeholder}</option>}{options.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}</select> })
