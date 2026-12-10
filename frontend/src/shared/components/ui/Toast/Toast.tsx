import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import styles from './Toast.module.scss'
import { Context } from './context'
type Notice = { id: number; message: string; type: 'success' | 'error' }
export function ToastProvider({ children }: { children: ReactNode }) {
  const [notices, setNotices] = useState<Notice[]>([]); const next = useRef(0); const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>())
  const remove = useCallback((id: number) => { const timer = timers.current.get(id); if (timer) clearTimeout(timer); timers.current.delete(id); setNotices(items => items.filter(item => item.id !== id)) }, [])
  const add = useCallback((type: Notice['type'], message: string) => { const id = next.current++; setNotices(items => [...items, { id, type, message }]); timers.current.set(id, setTimeout(() => remove(id), 5000)) }, [remove])
  useEffect(() => { const current = timers.current; return () => { current.forEach(clearTimeout); current.clear() } }, [])
  return <Context.Provider value={{ success: message => add('success', message), error: message => add('error', message) }}>{children}<div className={styles.container}>{notices.map(notice => <div key={notice.id} role={notice.type === 'error' ? 'alert' : 'status'} className={styles.notice}>{notice.message}<button type="button" aria-label="Cerrar aviso" onClick={() => remove(notice.id)}>×</button></div>)}</div></Context.Provider>
}
