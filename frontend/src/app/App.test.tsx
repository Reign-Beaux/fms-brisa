import { render } from '@testing-library/react'
import { expect, it } from 'vitest'
import App from './App'
it('monta App', () => { const { container } = render(<App />); expect(container).toBeInTheDocument() })
