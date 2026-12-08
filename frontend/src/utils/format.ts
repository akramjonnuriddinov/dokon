import type { Locale } from '../api/types'

const currency: Record<Locale, string> = {
    uz: 'so‘m',
    ru: 'сум',
}

const integer = new Intl.NumberFormat('ru-RU')
const decimal = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 })

export function formatMoney(value: number, locale: Locale): string {
    return `${integer.format(value)} ${currency[locale]}`
}

/** 12000 → "12 000" (for inputs and compact cells) */
export function formatNumber(value: number): string {
    return integer.format(value)
}

/** 1.5 → "1,5"; units are added by the caller. */
export function formatQty(value: number): string {
    return decimal.format(value)
}

export function formatDate(iso: string, withTime = true): string {
    return new Intl.DateTimeFormat('ru-RU', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        ...(withTime ? { hour: '2-digit', minute: '2-digit' } : {}),
    }).format(new Date(iso))
}

export function formatTime(iso: string): string {
    return new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
}

/** Local calendar date as YYYY-MM-DD. */
export function isoDay(date: Date = new Date()): string {
    const y = date.getFullYear()
    const m = String(date.getMonth() + 1).padStart(2, '0')
    const d = String(date.getDate()).padStart(2, '0')
    return `${y}-${m}-${d}`
}

/** Whole days between a past moment and now. */
export function daysSince(iso: string): number {
    const start = new Date(iso)
    start.setHours(0, 0, 0, 0)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    return Math.round((today.getTime() - start.getTime()) / 86_400_000)
}

/** Days until a YYYY-MM-DD date (negative when it has passed). */
export function daysUntil(day: string): number {
    const [y, m, d] = day.split('-').map(Number)
    const target = new Date(y, m - 1, d)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    return Math.round((target.getTime() - today.getTime()) / 86_400_000)
}

/** +998901234567 → +998 90 123 45 67 */
export function formatPhone(phone: string | null): string {
    if (!phone) return ''
    const m = phone.match(/^\+?998(\d{2})(\d{3})(\d{2})(\d{2})$/)
    return m ? `+998 ${m[1]} ${m[2]} ${m[3]} ${m[4]}` : phone
}

/** Formats up to 9 local digits as "90 123 45 67" while typing. */
export function formatLocalPhoneInput(value: string): string {
    const d = value.replace(/\D/g, '').slice(0, 9)
    return [d.slice(0, 2), d.slice(2, 5), d.slice(5, 7), d.slice(7, 9)].filter(Boolean).join(' ')
}

/** "+998901234567" → "90 123 45 67" for editing */
export function toLocalPhone(phone: string | null): string {
    if (!phone) return ''
    return formatLocalPhoneInput(phone.replace(/^\+?998/, ''))
}

export function telHref(phone: string): string {
    return `tel:${phone.replace(/[^\d+]/g, '')}`
}

/**
 * Line total exactly as the server computes it: quantity in thousandths,
 * price × quantity rounded half up, all in integers.
 */
export function lineTotal(price: number, quantity: number): number {
    const milli = Math.round(quantity * 1000)
    return Math.floor((price * milli + 500) / 1000)
}
