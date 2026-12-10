import { createBrowserRouter, Navigate, type RouteObject } from 'react-router-dom'
import { LoginPage, SessionGuard } from '../domains/session'
import { AppLayout } from './layout/AppLayout'
import { Page } from './pages/Page'
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  { path: '/', element: <SessionGuard><AppLayout /></SessionGuard>, children: [
    { index: true, element: <Navigate to="/rayado" replace /> },
    ...([['rayado', 'Rayado'], ['cuentas', 'Cuentas'], ['cuentas/:id', 'Detalle de cuenta'], ['tdc', 'TDC'], ['tdc/:id', 'Detalle de TDC'], ['catalogos/bancos', 'Bancos'], ['catalogos/servicios', 'Servicios'], ['catalogos/tipos-de-movimiento', 'Tipos de movimiento'], ['conciliacion', 'Conciliación'], ['*', 'Página no encontrada']] as const).map(([path, title]) => ({ path, element: <Page title={title} /> }))
  ] }
]
export const router = createBrowserRouter(routes)
