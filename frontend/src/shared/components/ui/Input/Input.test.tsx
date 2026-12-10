import { createRef } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Input } from './Input'
it('reenvía ref, atributos y cambios', () => { const ref = createRef<HTMLInputElement>(); const change = vi.fn(); render(<Input ref={ref} aria-label="Nombre" required onChange={change} />); const input = screen.getByLabelText('Nombre'); expect(ref.current).toBe(input); expect(input).toBeRequired(); fireEvent.change(input, { target: { value: 'Ana' } }); expect(change).toHaveBeenCalled() })
