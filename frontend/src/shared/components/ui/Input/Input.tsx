import { forwardRef, type InputHTMLAttributes } from 'react'
import styles from './Input.module.scss'
export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(function Input({ className, ...props }, ref) { return <input {...props} ref={ref} className={[styles.input, className].filter(Boolean).join(' ')} /> })
