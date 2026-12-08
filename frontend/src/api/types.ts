export type Locale = 'uz' | 'ru'
export type Role = 'owner' | 'seller'
export type Unit = 'dona' | 'kg' | 'litr'
export type PayMethod = 'cash' | 'card'

export interface Page<T> {
    items: T[]
    total: number
    page: number
    limit: number
}

export interface User {
    id: number
    role: Role
    name: string
    username?: string
    locale: Locale
    is_active: boolean
    created_at: string
}

export interface PinUser {
    id: number
    name: string
}

export interface AuthResponse {
    access_token: string
    access_expires_at: string
    refresh_token: string
    user: User
}

export type Settings = Record<string, string>

export interface Category {
    id: number
    name: string
    products_count: number
}

export interface Product {
    id: number
    name: string
    category_id: number | null
    category_name: string | null
    unit: Unit
    barcode: string | null
    /** Absent for sellers. */
    cost_price?: number
    sell_price: number
    stock: number
    low_stock: number
    expiry_date: string | null
    is_active: boolean
    created_at: string
    updated_at: string
}

export interface ProductInput {
    name: string
    category_id: number | null
    category_name?: string | null
    unit: Unit
    barcode: string | null
    cost_price: number
    sell_price: number
    low_stock: number
    expiry_date: string | null
    stock?: number
    is_active?: boolean
}

export interface BulkRow extends Partial<ProductInput> {
    id?: number
}

export interface BulkResult {
    created: number
    updated: number
    errors: { row: number; code: string; field?: string; params?: Record<string, unknown> }[]
}

export type MovementType = 'initial' | 'sale' | 'sale_cancel' | 'receipt' | 'adjustment'

export interface StockMovement {
    id: number
    product_id: number
    type: MovementType
    quantity: number
    stock_after: number
    sale_id: number | null
    receipt_id: number | null
    user_name: string
    note: string
    created_at: string
}

export interface SaleItem {
    id: number
    product_id: number
    name: string
    unit: Unit
    quantity: number
    price: number
    cost_price?: number
    total: number
}

export type SaleStatus = 'completed' | 'cancelled'

export interface Sale {
    id: number
    shift_id: number
    user_id: number
    user_name: string
    customer_id: number | null
    customer_name: string | null
    total: number
    cash: number
    card: number
    debt: number
    profit?: number
    status: SaleStatus
    cancel_reason: string | null
    cancelled_by_name: string | null
    cancelled_at: string | null
    created_at: string
    items: SaleItem[]
}

export interface SaleRow {
    id: number
    shift_id: number
    user_id: number
    customer_id: number | null
    total: number
    cash_amount: number
    card_amount: number
    debt_amount: number
    status: SaleStatus
    cancel_reason: string | null
    created_at: string
    user_name: string
    customer_name: string | null
    items_count: number
}

export interface CheckoutInput {
    client_uid: string
    items: { product_id: number; quantity: number }[]
    customer_id: number | null
    cash: number
    card: number
    debt: number
    total: number
}

export interface Customer {
    id: number
    name: string
    phone: string | null
    note: string
    is_active: boolean
    balance: number
    debt_since: string | null
    last_payment_at: string | null
    created_at: string
}

export interface CustomerInput {
    name: string
    phone: string | null
    note: string
}

export type LedgerType = 'sale' | 'payment' | 'writeoff' | 'sale_cancel'

export interface LedgerEntry {
    id: number
    customer_id: number
    type: LedgerType
    amount: number
    method: PayMethod | null
    sale_id: number | null
    shift_id: number | null
    user_name: string
    note: string
    created_at: string
    balance_after: number
}

export interface ShiftTotals {
    sales_count: number
    sales_total: number
    cash_sales: number
    card_sales: number
    debt_sales: number
    cash_debt_payments: number
    card_debt_payments: number
    cash_in: number
    cash_out: number
}

export interface CashMovement {
    id: number
    type: 'in' | 'out'
    amount: number
    note: string
    user_name: string
    created_at: string
}

export interface Shift {
    id: number
    opened_by: number
    opened_by_name: string
    opened_at: string
    opening_cash: number
    closed_by_name: string | null
    closed_at: string | null
    counted_cash: number | null
    expected_cash: number
    difference: number | null
    note: string
    totals: ShiftTotals
    movements: CashMovement[] | null
}

export interface ReceiptItem {
    product_id: number
    product_name: string
    unit: Unit
    quantity: number
    cost_price?: number
    total?: number
}

export interface Receipt {
    id: number
    supplier: string
    note: string
    total_cost?: number
    user_name: string
    items_count: number
    created_at: string
    items?: ReceiptItem[]
}

export interface ReceiptInput {
    supplier: string
    note: string
    items: {
        product_id: number
        quantity: number
        cost_price?: number | null
        sell_price?: number | null
        expiry_date?: string | null
    }[]
}

export type Period = 'day' | 'week' | 'month'

export interface ReportDay {
    date: string
    sales_count: number
    revenue: number
    profit: number
}

export interface TopProduct {
    product_id: number
    name: string
    unit: Unit
    quantity: number
    revenue: number
    profit: number
}

export interface Report {
    period: Period
    from: string
    to: string
    sales_count: number
    cancelled_count: number
    revenue: number
    cost: number
    profit: number
    average_check: number
    cash: number
    card: number
    debt: number
    debt_paid_cash: number
    debt_paid_card: number
    debt_written_off: number
    debt_total: number
    debtors: number
    days: ReportDay[]
    top_products: TopProduct[]
}

export interface StockReport {
    low: { id: number; name: string; unit: Unit; stock: number; low_stock: number }[]
    expiring: { id: number; name: string; unit: Unit; stock: number; expiry_date: string }[]
    slow: { id: number; name: string; unit: Unit; stock: number; stock_value: number; last_sold_at: string | null }[]
    slow_days: number
    cost_value: number
    sell_value: number
}

export interface Alerts {
    low_stock: number
    expiring: number
}
