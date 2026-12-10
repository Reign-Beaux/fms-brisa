import { useLocation } from 'react-router-dom'
import { PageErrorBoundary } from '../errors/PageErrorBoundary'
import { PlaceholderPage } from './PlaceholderPage'
export function Page({ title }: { title: string }) { const location = useLocation(); return <PageErrorBoundary key={location.pathname}><PlaceholderPage title={title} /></PageErrorBoundary> }
