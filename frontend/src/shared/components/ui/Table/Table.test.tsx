import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { Table } from './Table'
it('renderiza celdas y vacío', () => { const columns = [{ key: 'name', header: 'Nombre', render: (row: { name: string }) => row.name }]; const { rerender } = render(<Table columns={columns} rows={[{ name: 'Ana' }]} rowKey={row => row.name} />); expect(screen.getByText('Ana')).toHaveAttribute('data-label', 'Nombre'); rerender(<Table columns={columns} rows={[]} rowKey={row => row.name} emptyMessage="Vacío" />); expect(screen.getByText('Vacío')).toBeInTheDocument() })
it('coloca el pie en tfoot incluso sin filas', () => { const { container } = render(<Table columns={[{ key: 'name', header: 'Nombre', render: (row: string) => row }]} rows={[]} rowKey={row => row} footer={<tr><td>Totales</td></tr>} />); expect(container.querySelector('tfoot')).toHaveTextContent('Totales') })
