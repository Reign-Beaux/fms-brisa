import type { ReactNode } from 'react'
import styles from './FormField.module.scss'
// El consumidor asigna aria-invalid y aria-describedby al control cuando corresponda.
export function FormField({ label, htmlFor, error, children }: { label: string; htmlFor: string; error?: string; children: ReactNode }) { return <div className={styles.field}><label htmlFor={htmlFor}>{label}</label>{children}{error && <div id={`${htmlFor}-error`} role="alert" className={styles.error}>{error}</div>}</div> }
