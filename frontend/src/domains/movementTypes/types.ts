export type MovementType = { id: string; name: string; applies_to: 'account' | 'credit_card'; direction: 'income' | 'expense'; is_credit_card_payment: boolean }
export type MovementTypeInput = Pick<MovementType, 'name' | 'applies_to' | 'direction'>
