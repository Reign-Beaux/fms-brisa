import { createContext } from 'react'
export type ToastAPI = { success: (message: string) => void; error: (message: string) => void }
export const Context = createContext<ToastAPI | null>(null)
