import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, FormField, Select, Spinner } from '../../../shared/components/ui'
import { useLogin, useUsers } from '../hooks'
import styles from './LoginPage.module.scss'
export function LoginPage() {
  const [selected, setSelected] = useState(''); const users = useUsers(); const login = useLogin(); const navigate = useNavigate()
  return <main className={styles.page}><div className={styles.card}><h1>Iniciar sesión</h1>
    {users.isPending && <Spinner />}
    {users.isError && <><p role="alert">{users.error.message}</p><Button onClick={() => void users.refetch()}>Reintentar</Button></>}
    {users.isSuccess && users.data.length === 0 && <p>No hay usuarios registrados</p>}
    <form onSubmit={event => { event.preventDefault(); if (selected) login.mutate(selected, { onSuccess: () => void navigate('/rayado', { replace: true }) }) }}>
      <FormField label="Usuario" htmlFor="user"><Select id="user" value={selected} onChange={event => setSelected(event.target.value)} placeholder="Selecciona un usuario" options={(users.data ?? []).map(user => ({ value: user.id, label: `${user.name} ${user.lastname}` }))} disabled={!users.isSuccess || users.data.length === 0} /></FormField>
      {login.isError && <p role="alert">{login.error.message}</p>}
      <Button type="submit" disabled={!selected || !users.isSuccess} loading={login.isPending}>Entrar</Button>
    </form>
  </div></main>
}
