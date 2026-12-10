import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { MonthPicker } from './MonthPicker'
it('cambia de año en ambos sentidos', () => { const change = vi.fn(); const { rerender } = render(<MonthPicker value="2026-12" onChange={change} />); expect(screen.getByText('diciembre de 2026')).toBeInTheDocument(); fireEvent.click(screen.getByRole('button', { name: 'Mes siguiente' })); expect(change).toHaveBeenCalledWith('2027-01'); rerender(<MonthPicker value="2026-01" onChange={change} />); fireEvent.click(screen.getByRole('button', { name: 'Mes anterior' })); expect(change).toHaveBeenCalledWith('2025-12'); expect(() => rerender(<MonthPicker value="2026-13" onChange={change} />)).toThrow('2026-13') })
