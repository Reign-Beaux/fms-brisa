export type LedgerMovement = { id: string; account_id: string; account_type: 'bank' | 'cash'; bank_name: string | null; account_number: string | null; account_user_name: string | null; amount: string; movement_type_name: string | null; service_name: string | null; description: string | null; credit_card_name: string | null; created_by_name: string }
export type LedgerDay = { date: string; movements: LedgerMovement[]; income_total: string; expense_total: string }
export type LedgerCreditCard = { credit_card_id: string; name: string; bank_name: string; user_name: string; charges_total: string }
export type Ledger = { month: string; days: LedgerDay[]; income_total: string; expense_total: string; net_total: string; credit_cards: LedgerCreditCard[] }
