import { request } from './http'
import type {
    Alerts,
    AuthResponse,
    BulkResult,
    BulkRow,
    Category,
    CheckoutInput,
    Customer,
    CustomerInput,
    LedgerEntry,
    Locale,
    Page,
    Period,
    PayMethod,
    PinUser,
    Product,
    ProductInput,
    Receipt,
    ReceiptInput,
    Report,
    Sale,
    SaleRow,
    Settings,
    Shift,
    StockMovement,
    StockReport,
    User,
} from './types'

type Q = Record<string, string | number | boolean | undefined | null>

export const authApi = {
    login: (username: string, password: string) =>
        request<AuthResponse>('/auth/login', { method: 'POST', body: { username, password }, anonymous: true }),
    pinUsers: () => request<PinUser[]>('/auth/pin-users', { anonymous: true }),
    loginPin: (user_id: number, pin: string) =>
        request<AuthResponse>('/auth/pin', { method: 'POST', body: { user_id, pin }, anonymous: true }),
    logout: (refresh_token: string) =>
        request<void>('/auth/logout', { method: 'POST', body: { refresh_token }, anonymous: true }),
    me: () => request<User>('/me'),
    setLocale: (locale: Locale) => request<void>('/me/locale', { method: 'PATCH', body: { locale } }),
    changePassword: (current: string, next: string) =>
        request<void>('/me/password', { method: 'POST', body: { current, next } }),
}

export const usersApi = {
    list: () => request<User[]>('/users'),
    createSeller: (name: string, pin: string) => request<User>('/users', { method: 'POST', body: { name, pin } }),
    update: (id: number, name: string, is_active: boolean) =>
        request<User>(`/users/${id}`, { method: 'PUT', body: { name, is_active } }),
    setPin: (id: number, pin: string) => request<void>(`/users/${id}/pin`, { method: 'POST', body: { pin } }),
}

export const settingsApi = {
    get: () => request<Settings>('/settings'),
    save: (values: Settings) => request<Settings>('/settings', { method: 'PUT', body: values }),
}

export const productsApi = {
    list: (query: Q) => request<Page<Product>>('/products', { query }),
    search: (q: string) => request<Product[]>('/products/search', { query: { q } }),
    popular: () => request<Product[]>('/products/popular'),
    byBarcode: (code: string) => request<Product>(`/products/barcode/${encodeURIComponent(code)}`),
    get: (id: number) => request<Product>(`/products/${id}`),
    movements: (id: number) => request<StockMovement[]>(`/products/${id}/movements`),
    create: (input: ProductInput) => request<Product>('/products', { method: 'POST', body: input }),
    update: (id: number, input: ProductInput) => request<Product>(`/products/${id}`, { method: 'PUT', body: input }),
    setActive: (id: number, is_active: boolean) =>
        request<Product>(`/products/${id}/active`, { method: 'POST', body: { is_active } }),
    adjust: (id: number, stock: number, note: string) =>
        request<Product>(`/products/${id}/adjust`, { method: 'POST', body: { stock, note } }),
    bulk: (rows: BulkRow[]) => request<BulkResult>('/products/bulk', { method: 'POST', body: { rows } }),
    exportCsv: () => request<Response>('/products-export', { raw: true }),
    importCsv: (file: File) => {
        const body = new FormData()
        body.append('file', file)
        return request<BulkResult>('/products-import', { method: 'POST', body })
    },
}

export const categoriesApi = {
    list: () => request<Category[]>('/categories'),
    create: (name: string) => request<Category>('/categories', { method: 'POST', body: { name } }),
    rename: (id: number, name: string) => request<Category>(`/categories/${id}`, { method: 'PUT', body: { name } }),
    remove: (id: number) => request<void>(`/categories/${id}`, { method: 'DELETE' }),
}

export const salesApi = {
    checkout: (input: CheckoutInput) => request<Sale>('/sales', { method: 'POST', body: input }),
    list: (query: Q) => request<Page<SaleRow>>('/sales', { query }),
    get: (id: number) => request<Sale>(`/sales/${id}`),
    cancel: (id: number, reason: string) => request<Sale>(`/sales/${id}/cancel`, { method: 'POST', body: { reason } }),
}

export const customersApi = {
    list: (query: Q) => request<Page<Customer>>('/customers', { query }),
    get: (id: number) => request<{ customer: Customer; ledger: LedgerEntry[] }>(`/customers/${id}`),
    summary: () => request<{ debt_total: number; debtors: number }>('/customers/summary'),
    create: (input: CustomerInput) => request<Customer>('/customers', { method: 'POST', body: input }),
    update: (id: number, input: CustomerInput) =>
        request<Customer>(`/customers/${id}`, { method: 'PUT', body: input }),
    archive: (id: number) => request<void>(`/customers/${id}`, { method: 'DELETE' }),
    pay: (id: number, amount: number, method: PayMethod, note: string) =>
        request<Customer>(`/customers/${id}/payments`, { method: 'POST', body: { amount, method, note } }),
    writeOff: (id: number, amount: number, reason: string) =>
        request<Customer>(`/customers/${id}/writeoff`, { method: 'POST', body: { amount, reason } }),
}

export const shiftsApi = {
    current: () => request<{ shift: Shift | null }>('/shifts/current'),
    open: (opening_cash: number) =>
        request<{ shift: Shift }>('/shifts/open', { method: 'POST', body: { opening_cash } }),
    cash: (type: 'in' | 'out', amount: number, note: string) =>
        request<{ shift: Shift }>('/shifts/cash', { method: 'POST', body: { type, amount, note } }),
    close: (counted_cash: number, note: string) =>
        request<Shift>('/shifts/close', { method: 'POST', body: { counted_cash, note } }),
    list: (query: Q) => request<Page<Shift>>('/shifts', { query }),
    get: (id: number) => request<Shift>(`/shifts/${id}`),
}

export const receiptsApi = {
    list: (query: Q) => request<Page<Receipt>>('/receipts', { query }),
    get: (id: number) => request<Receipt>(`/receipts/${id}`),
    create: (input: ReceiptInput) => request<Receipt>('/receipts', { method: 'POST', body: input }),
    suppliers: () => request<string[]>('/receipts/suppliers'),
}

export const reportsApi = {
    summary: (period: Period, date: string) => request<Report>('/reports/summary', { query: { period, date } }),
    stock: () => request<StockReport>('/reports/stock'),
    alerts: () => request<Alerts>('/alerts'),
}
