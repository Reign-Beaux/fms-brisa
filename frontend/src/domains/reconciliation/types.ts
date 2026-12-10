export interface ReconciliationItem { account_id: string; account_type: 'bank' | 'cash'; bank_name: string | null; account_number: string | null; user_name: string | null; calculated_balance: string; real_balance: string | null; checked_at: string | null; checked_by_name: string | null; difference: string | null }
export interface Reconciliation { items: ReconciliationItem[]; calculated_total: string; real_total: string; difference_total: string }
export interface BalanceCheck { id: string; account_id: string; amount: string; checked_at: string; created_by: string; created_by_name: string }
export interface BalanceCheckInput { account_id: string; amount: string }
