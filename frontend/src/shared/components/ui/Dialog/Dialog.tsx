import { useEffect, useId, useRef, type ReactNode } from 'react'
import styles from './Dialog.module.scss'
export function Dialog({ open, onClose, title, children }: { open: boolean; onClose: () => void; title: string; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null); const titleId = useId()
  useEffect(() => {
    const dialog = ref.current
    if (!dialog || !open) return
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null
    if (!dialog.open) dialog.showModal()
    return () => { if (dialog.open) dialog.close(); previous?.focus() }
  }, [open])
  return <dialog ref={ref} aria-labelledby={titleId} className={styles.dialog} onCancel={event => { event.preventDefault(); onClose() }}><h2 id={titleId}>{title}</h2>{children}</dialog>
}
