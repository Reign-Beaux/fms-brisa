import { useRef, useState } from 'react'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, ConfirmDialog, Spinner, Table, useToast } from '../../../shared/components/ui'
import { useActions, useList } from '../hooks'
import type { Bank } from '../types'
import { BanksFormDialog } from './BanksFormDialog'
import styles from './BanksPage.module.scss'
export function BanksPage() {
 const list = useList(); const actions = useActions(); const toast = useToast(); const [editing, setEditing] = useState<Bank | null | undefined>(undefined); const [deleting, setDeleting] = useState<Bank | null>(null)
 const removing = useRef(false)
 async function remove() { if (!deleting || removing.current) return; removing.current = true; try { await actions.remove.mutateAsync(deleting.id) } catch (error) { if (error instanceof ApiError && error.status === 404) void actions.refresh(); toast.error(error instanceof Error ? error.message : 'Ocurrió un error') } finally { setDeleting(null); removing.current = false } }
 return <section><div className={styles.header}><h1>Bancos</h1><Button onClick={() => setEditing(null)}>Agregar</Button></div>{list.isPending ? <Spinner /> : list.isError ? <div><p role="alert">{list.error.message}</p><Button onClick={() => void list.refetch()}>Reintentar</Button></div> : <Table rows={list.data} rowKey={row => row.id} emptyMessage="No hay bancos registrados" columns={[{ key: 'name', header: 'Nombre', render: row => <span className={styles.name}>{row.name}</span> }, { key: 'actions', header: 'Acciones', render: row => <div className={styles.actions}><Button variant="secondary" aria-label={`Editar ${row.name}`} onClick={() => setEditing(row)}>Editar</Button><Button variant="danger" aria-label={`Borrar ${row.name}`} onClick={() => setDeleting(row)}>Borrar</Button></div> }]} />}{editing !== undefined && <BanksFormDialog item={editing} close={() => setEditing(undefined)} refresh={actions.refresh} pending={actions.create.isPending || actions.update.isPending} save={input => editing ? actions.update.mutateAsync({ id: editing.id, input }) : actions.create.mutateAsync(input)} />}{deleting && <ConfirmDialog open title="Borrar banco" message={`¿Borrar "${deleting.name}"? Esta acción no se puede deshacer.`} confirmLabel="Borrar" danger loading={actions.remove.isPending} onConfirm={() => void remove()} onCancel={() => { if (!removing.current) setDeleting(null) }} />}</section>
}
