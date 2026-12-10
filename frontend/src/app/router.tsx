import { ReconciliationPage } from '../domains/reconciliation'
import { LedgerPage } from '../domains/ledger'
import { BanksPage } from '../domains/banks'
import { AccountMovementsPage } from '../domains/accountMovements'
import { AccountsPage } from '../domains/accounts'
import { CreditCardMovementsPage } from '../domains/creditCardMovements'
import { CreditCardsPage } from '../domains/creditCards'
import { ServicesPage } from '../domains/services'
import { MovementTypesPage } from '../domains/movementTypes'
import { createBrowserRouter, Navigate, type RouteObject } from 'react-router-dom'
import { LoginPage, SessionGuard } from '../domains/session'
import { AppLayout } from './layout/AppLayout'
import { Page } from './pages/Page'
export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  { path: '/', element: <SessionGuard><AppLayout /></SessionGuard>, children: [
    { index: true, element: <Navigate to="/rayado" replace /> },
    { path: 'catalogos/bancos', element: <Page title="Bancos"><BanksPage /></Page> },
    { path: 'catalogos/servicios', element: <Page title="Servicios"><ServicesPage /></Page> },
    { path: 'catalogos/tipos-de-movimiento', element: <Page title="Tipos de movimiento"><MovementTypesPage /></Page> },
    { path: 'cuentas', element: <Page title="Cuentas"><AccountsPage /></Page> },
    { path: 'cuentas/:id', element: <Page title="Detalle de cuenta"><AccountMovementsPage /></Page> },
    { path: 'tdc', element: <Page title="TDC"><CreditCardsPage /></Page> },
    { path: 'tdc/:id', element: <Page title="Detalle de TDC"><CreditCardMovementsPage /></Page> },
    { path: 'rayado', element: <Page title="Rayado"><LedgerPage /></Page> },
    { path: 'conciliacion', element: <Page title="Conciliación"><ReconciliationPage /></Page> },
    ...([['*', 'Página no encontrada']] as const).map(([path, title]) => ({ path, element: <Page title={title} /> }))
  ] }
]
export const router = createBrowserRouter(routes)
