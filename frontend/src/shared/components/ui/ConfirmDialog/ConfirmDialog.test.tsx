import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { ConfirmDialog } from './ConfirmDialog'
it('llama confirmar y cancelar', () => { const confirm = vi.fn(), cancel = vi.fn(); render(<ConfirmDialog open title="Eliminar" message="¿Seguro?" onConfirm={confirm} onCancel={cancel} />); fireEvent.click(screen.getByRole('button', { name: 'Confirmar' })); fireEvent.click(screen.getByRole('button', { name: 'Cancelar' })); expect(confirm).toHaveBeenCalledOnce(); expect(cancel).toHaveBeenCalledOnce() })
