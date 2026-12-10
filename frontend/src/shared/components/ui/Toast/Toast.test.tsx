import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { ToastProvider } from './Toast'
import { useToast } from './useToast'
afterEach(() => vi.useRealTimers())
function Controls() { const toast = useToast(); return <><button onClick={() => toast.success('Listo')}>Éxito</button><button onClick={() => toast.error('Falló')}>Error</button></> }
it('muestra y cierra avisos manualmente y por tiempo', () => { vi.useFakeTimers(); render(<ToastProvider><Controls /></ToastProvider>); fireEvent.click(screen.getByText('Éxito')); fireEvent.click(screen.getByText('Error')); expect(screen.getByRole('status')).toHaveTextContent('Listo'); expect(screen.getByRole('alert')).toHaveTextContent('Falló'); fireEvent.click(screen.getAllByRole('button', { name: 'Cerrar aviso' })[0]); expect(screen.queryByRole('status')).not.toBeInTheDocument(); act(() => vi.advanceTimersByTime(5000)); expect(screen.queryByRole('alert')).not.toBeInTheDocument() })
it('exige provider', () => { const log = vi.spyOn(console, 'error').mockImplementation(() => {}); expect(() => render(<Controls />)).toThrow('useToast debe usarse dentro de ToastProvider'); log.mockRestore() })
