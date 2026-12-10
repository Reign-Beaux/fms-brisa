import { createRef } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Select } from './Select'
it('reenvía ref, atributos y cambios', () => { const ref = createRef<HTMLSelectElement>(); const change = vi.fn(); render(<Select ref={ref} aria-label="Tipo" required placeholder="Elige" options={[{ value: 'a', label: 'A' }]} onChange={change} />); const input = screen.getByLabelText('Tipo'); expect(ref.current).toBe(input); expect(input).toBeRequired(); fireEvent.change(input, { target: { value: 'a' } }); expect(change).toHaveBeenCalled() })
