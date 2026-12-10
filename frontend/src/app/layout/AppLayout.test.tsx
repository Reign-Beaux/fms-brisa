import { render, screen, fireEvent } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { expect, it } from 'vitest'
import { routes } from '../router'
it('alterna el menú y lo cierra al elegir un enlace', async () => {
  render(<RouterProvider router={createMemoryRouter(routes, { initialEntries: ['/rayado'] })} />)
  const button = screen.getByRole('button', { name: 'Abrir menú' }); expect(button).toHaveAttribute('aria-expanded', 'false'); fireEvent.click(button); expect(button).toHaveAttribute('aria-expanded', 'true')
  for (const name of ['Rayado', 'Cuentas', 'TDC', 'Bancos', 'Servicios', 'Tipos de movimiento', 'Conciliación']) expect(screen.getByRole('link', { name })).toBeInTheDocument()
  fireEvent.click(screen.getByRole('link', { name: 'Cuentas' })); expect(await screen.findByRole('heading', { name: 'Cuentas' })).toBeInTheDocument(); expect(button).toHaveAttribute('aria-expanded', 'false')
})
