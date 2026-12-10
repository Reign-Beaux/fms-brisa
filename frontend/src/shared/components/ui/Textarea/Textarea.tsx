import { forwardRef, type TextareaHTMLAttributes } from 'react'
import styles from './Textarea.module.scss'
export const Textarea = forwardRef<HTMLTextAreaElement, TextareaHTMLAttributes<HTMLTextAreaElement>>(function Textarea({ className, ...props }, ref) { return <textarea {...props} ref={ref} className={[styles.textarea, className].filter(Boolean).join(' ')} /> })
