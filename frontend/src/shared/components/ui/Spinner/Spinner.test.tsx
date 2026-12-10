import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { Spinner } from './Spinner'
it('anuncia carga', () => { render(<Spinner />); expect(screen.getByRole('status', { name: 'Cargando' })).toBeInTheDocument() })
