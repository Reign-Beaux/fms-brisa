import { render, screen, fireEvent } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { PageErrorBoundary } from './PageErrorBoundary'
it('permite reintentar después de un error', () => {
  const log = vi.spyOn(console, 'error').mockImplementation(() => {}); let fails = true
  function Child() { if (fails) throw new Error('falló'); return <p>Recuperado</p> }
  render(<PageErrorBoundary><Child /></PageErrorBoundary>); expect(screen.getByRole('alert')).toHaveTextContent('Ocurrió un error'); fails = false; fireEvent.click(screen.getByRole('button', { name: 'Reintentar' })); expect(screen.getByText('Recuperado')).toBeInTheDocument(); expect(log).toHaveBeenCalled(); log.mockRestore()
})
