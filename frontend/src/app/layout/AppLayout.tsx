import { useState } from 'react'
import { NavLink, Outlet, useLocation } from 'react-router-dom'
import { CurrentUser } from '../../domains/session'
import { Button } from '../../shared/components/ui'
import styles from './AppLayout.module.scss'
const links = [ ['Rayado', '/rayado'], ['Cuentas', '/cuentas'], ['TDC', '/tdc'] ]
const catalogs = [ ['Bancos', '/catalogos/bancos'], ['Servicios', '/catalogos/servicios'], ['Tipos de movimiento', '/catalogos/tipos-de-movimiento'] ]
export function AppLayout() {
  const location = useLocation(); const [menu, setMenu] = useState({ path: location.pathname, open: false }); const open = menu.path === location.pathname && menu.open
  const setOpen = (value: boolean) => setMenu({ path: location.pathname, open: value })
  const link = ([label, path]: string[]) => <NavLink key={path} to={path} className={({ isActive }) => [styles.link, isActive && styles.active].filter(Boolean).join(' ')} onClick={() => setOpen(false)}>{label}</NavLink>
  return <><header className={styles.header}><strong>FMS</strong><Button className={styles.menuButton} aria-label="Abrir menú" aria-expanded={open} aria-controls="main-menu" onClick={() => setOpen(!open)}>Menú</Button><div className={styles.user}><CurrentUser /></div></header><div className={styles.shell}><nav id="main-menu" aria-label="Menú principal" className={[styles.nav, open && styles.open].filter(Boolean).join(' ')}>{links.map(link)}<span className={styles.group}>Catálogos</span>{catalogs.map(link)}{link(['Conciliación', '/conciliacion'])}</nav><main className={styles.main}><Outlet /></main></div></>
}
