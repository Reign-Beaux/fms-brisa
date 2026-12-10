import { Button, useToast } from '../../../shared/components/ui'
import { useLogout, useSession } from '../hooks'
import styles from './CurrentUser.module.scss'
export function CurrentUser() {
  const session = useSession(); const logout = useLogout(); const toast = useToast()
  if (!session.data) return null
  const name = `${session.data.name} ${session.data.lastname}`
  return <><span className={styles.name} title={name}>{name}</span><Button variant="secondary" loading={logout.isPending} onClick={() => logout.mutate(undefined, { onError: error => toast.error(error.message) })}>Cambiar usuario</Button></>
}
