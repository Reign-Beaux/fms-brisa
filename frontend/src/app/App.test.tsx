import { vi } from 'vitest'
vi.mock('../domains/session/api', () => ({ getSession: vi.fn().mockResolvedValue({ id: '1', name: 'Ana', lastname: 'López' }), listUsers: vi.fn().mockResolvedValue([]), createSession: vi.fn(), deleteSession: vi.fn() }))
import { render } from '@testing-library/react'
import { expect, it } from 'vitest'
import App from './App'
it('monta App', () => { const { container } = render(<App />); expect(container).toBeInTheDocument() })
