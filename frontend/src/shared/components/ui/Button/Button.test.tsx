import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Button } from './Button'
it('aplica variantes y deshabilita durante carga', () => { const click = vi.fn(); const { rerender } = render(<Button variant="danger" onClick={click}>Guardar</Button>); const button = screen.getByRole('button'); expect(button.className).toContain('danger'); rerender(<Button loading onClick={click}>Guardar</Button>); expect(button).toBeDisabled(); expect(screen.getByRole('status')).toBeInTheDocument(); fireEvent.click(button); expect(click).not.toHaveBeenCalled(); rerender(<Button disabled>Guardar</Button>); expect(button).toBeDisabled() })
