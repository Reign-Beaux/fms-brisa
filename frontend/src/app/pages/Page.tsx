import type { ReactNode } from 'react'
import { useLocation } from 'react-router-dom'
import { PageErrorBoundary } from '../errors/PageErrorBoundary'
import { PlaceholderPage } from './PlaceholderPage'
export function Page({ title, children }: { title: string; children?: ReactNode }) { const location = useLocation(); return <PageErrorBoundary key={location.pathname}>{children ?? <PlaceholderPage title={title} />}</PageErrorBoundary> }
