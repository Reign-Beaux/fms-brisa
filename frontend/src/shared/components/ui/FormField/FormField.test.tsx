import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { FormField } from './FormField'
it('asocia etiqueta y muestra error', () => { render(<FormField label="Nombre" htmlFor="name" error="Obligatorio"><input id="name" /></FormField>); expect(screen.getByLabelText('Nombre')).toBeInTheDocument(); expect(screen.getByRole('alert')).toHaveTextContent('Obligatorio') })
