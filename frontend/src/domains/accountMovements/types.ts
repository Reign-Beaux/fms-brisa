export type AccountMovement = { id: string; account_id: string; amount: string; occurred_at: string; movement_type_id: string | null; movement_type_name: string | null; service_id: string | null; service_name: string | null; description: string | null; credit_card_id: string | null; credit_card_name: string | null; created_by: string; created_by_name: string }
export type MovementList = { items: AccountMovement[]; balance: string }
export type MovementInput = Pick<AccountMovement, 'amount' | 'occurred_at' | 'movement_type_id' | 'service_id' | 'description' | 'credit_card_id'>
