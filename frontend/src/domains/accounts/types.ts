export type Account = { id: string; account_type: 'bank' | 'cash'; user_id: string | null; user_name: string | null; bank_id: string | null; bank_name: string | null; account_number: string | null; balance: string }
export type AccountInput = { bank_id: string; account_number: string }
