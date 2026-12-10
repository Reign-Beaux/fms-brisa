import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Dialog } from './Dialog'
it('abre modal y Esc solicita cerrar', () => { const close = vi.fn(); render(<Dialog open title="Título" onClose={close}>Contenido</Dialog>); const dialog = screen.getByRole('dialog', { name: 'Título' }); expect(dialog).toHaveAttribute('open'); fireEvent(dialog, new Event('cancel', { bubbles: false, cancelable: true })); expect(close).toHaveBeenCalledOnce() })
