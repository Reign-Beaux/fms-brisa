export type CreditCardMovement = { id: string; credit_card_id: string; amount: string; occurred_at: string; movement_type_id: string; movement_type_name: string; service_id: string | null; service_name: string | null; description: string | null; created_by: string; created_by_name: string; account_movement_id: string | null }
export type MovementList = { items: CreditCardMovement[]; charges_total: string; payments_total: string }
export type MovementInput = Pick<CreditCardMovement, 'amount' | 'occurred_at' | 'movement_type_id' | 'service_id' | 'description'>
