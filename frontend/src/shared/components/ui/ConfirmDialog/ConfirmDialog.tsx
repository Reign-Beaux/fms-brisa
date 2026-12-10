import { Dialog } from '../Dialog/Dialog'
import { Button } from '../Button/Button'
import styles from './ConfirmDialog.module.scss'
export function ConfirmDialog({ open, title, message, confirmLabel = 'Confirmar', cancelLabel = 'Cancelar', danger = false, loading = false, onConfirm, onCancel }: { open: boolean; title: string; message: string; confirmLabel?: string; cancelLabel?: string; danger?: boolean; loading?: boolean; onConfirm: () => void; onCancel: () => void }) { return <Dialog open={open} title={title} onClose={onCancel}><p>{message}</p><div className={styles.actions}><Button variant="secondary" onClick={onCancel}>{cancelLabel}</Button><Button variant={danger ? 'danger' : 'primary'} loading={loading} onClick={onConfirm}>{confirmLabel}</Button></div></Dialog> }
