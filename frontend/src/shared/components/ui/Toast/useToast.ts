import { useContext } from 'react'
import { Context, type ToastAPI } from './context'
export function useToast(): ToastAPI { const context = useContext(Context); if (!context) throw new Error('useToast debe usarse dentro de ToastProvider'); return context }
