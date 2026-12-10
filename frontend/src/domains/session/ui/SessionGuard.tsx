import type { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { ApiError } from '../../../core/errors/ApiError'
import { Button, Spinner } from '../../../shared/components/ui'
import { useSession } from '../hooks'
import styles from './LoginPage.module.scss'
export function SessionGuard({ children }: { children: ReactNode }) {
  const session = useSession()
  if (session.isPending) return <main className={styles.page}><Spinner /></main>
  if (session.isError) {
    if (session.error instanceof ApiError && session.error.status === 401) return <Navigate to="/login" replace />
    return <main className={styles.page}><div><p role="alert">{session.error.message}</p><Button onClick={() => void session.refetch()}>Reintentar</Button></div></main>
  }
  return children
}
