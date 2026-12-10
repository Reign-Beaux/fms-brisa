import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button } from '../../shared/components/ui'
import styles from './PageErrorBoundary.module.scss'
export class PageErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false }
  static getDerivedStateFromError() { return { failed: true } }
  componentDidCatch(error: Error, info: ErrorInfo) { console.error(error, info) }
  render() { return this.state.failed ? <div role="alert" className={styles.error}><p>Ocurrió un error al mostrar esta página.</p><Button onClick={() => this.setState({ failed: false })}>Reintentar</Button></div> : this.props.children }
}
