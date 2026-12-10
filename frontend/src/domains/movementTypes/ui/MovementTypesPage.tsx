import { useRef, useState } from 'react'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, ConfirmDialog, FormField, Select, Spinner, Table, useToast } from '../../../shared/components/ui'
import { useActions, useList } from '../hooks'
import type { MovementType } from '../types'
import { MovementTypesFormDialog } from './MovementTypesFormDialog'
import styles from './MovementTypesPage.module.scss'
export function MovementTypesPage() {
 const [filter, setFilter] = useState(''); const list = useList(filter); const actions = useActions(); const toast = useToast(); const [editing, setEditing] = useState<MovementType | null | undefined>(undefined); const [deleting, setDeleting] = useState<MovementType | null>(null)
 const removing = useRef(false)
 async function remove() { if (!deleting || removing.current) return; removing.current = true; try { await actions.remove.mutateAsync(deleting.id) } catch (error) { if (error instanceof ApiError && error.status === 404) void actions.refresh(); toast.error(error instanceof Error ? error.message : 'Ocurrió un error') } finally { setDeleting(null); removing.current = false } }
 return <section><div className={styles.header}><h1>Tipos de movimiento</h1><div className={styles.toolbar}><FormField label="Aplica a" htmlFor="movement-filter"><Select id="movement-filter" value={filter} onChange={e => setFilter(e.target.value)} options={[{value:'',label:'Todos'},{value:'account',label:'Cuenta'},{value:'credit_card',label:'TDC'}]} /></FormField><Button onClick={() => setEditing(null)}>Agregar</Button></div></div>{list.isPending ? <Spinner /> : list.isError ? <div><p role="alert">{list.error.message}</p><Button onClick={() => void list.refetch()}>Reintentar</Button></div> : <Table rows={list.data} rowKey={row => row.id} emptyMessage={filter ? 'No hay tipos de movimiento para este filtro' : 'No hay tipos de movimiento registrados'} columns={[
 { key:'name', header:'Nombre', render: row => <span className={styles.name}>{row.name} {row.is_credit_card_payment && <span>Pago a TDC</span>}</span> },
 { key:'applies', header:'Aplica a', render: row => ({ account:'Cuenta', credit_card:'TDC' } as Record<string,string>)[row.applies_to] ?? row.applies_to },
 { key:'direction', header:'Dirección', render: row => ({ income:'Ingreso', expense:'Egreso' } as Record<string,string>)[row.direction] ?? row.direction },
 { key:'actions', header:'Acciones', render: row => <div className={styles.actions}><Button variant="secondary" aria-label={`Editar ${row.name}`} onClick={() => setEditing(row)}>Editar</Button>{!row.is_credit_card_payment && <Button variant="danger" aria-label={`Borrar ${row.name}`} onClick={() => setDeleting(row)}>Borrar</Button>}</div> }
 ]} />}{editing !== undefined && <MovementTypesFormDialog item={editing} close={() => setEditing(undefined)} refresh={actions.refresh} pending={actions.create.isPending || actions.update.isPending} save={input => editing ? actions.update.mutateAsync({ id: editing.id, input }) : actions.create.mutateAsync(input)} />}{deleting && <ConfirmDialog open title="Borrar tipo de movimiento" message={`¿Borrar "${deleting.name}"? Esta acción no se puede deshacer.`} confirmLabel="Borrar" danger loading={actions.remove.isPending} onConfirm={() => void remove()} onCancel={() => { if (!removing.current) setDeleting(null) }} />}</section>
}
