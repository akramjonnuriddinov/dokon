export interface Payment {
    cash: number
    card: number
    debt: number
    customer_id: number | null
}

export type PayMethodChoice = 'cash' | 'card' | 'debt' | 'mixed'
