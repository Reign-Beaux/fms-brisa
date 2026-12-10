import { createRef } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Textarea } from './Textarea'
it('reenvía ref, atributos y cambios', () => { const ref = createRef<HTMLTextAreaElement>(); const change = vi.fn(); render(<Textarea ref={ref} aria-label="Nota" required onChange={change} />); const input = screen.getByLabelText('Nota'); expect(ref.current).toBe(input); expect(input).toBeRequired(); fireEvent.change(input, { target: { value: 'hola' } }); expect(change).toHaveBeenCalled() })
