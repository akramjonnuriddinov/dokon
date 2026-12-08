import { createI18n } from 'vue-i18n'
import type { Locale } from '../api/types'
import uz from './locales/uz.json'
import ru from './locales/ru.json'

const STORAGE_KEY = 'dokon-locale'

export type Messages = typeof uz

// Both locales must have exactly the same keys.
const messages: Record<Locale, Messages> = { uz, ru }

export const LOCALES: { code: Locale; label: string; short: string }[] = [
    { code: 'uz', label: 'O‘zbekcha', short: 'UZ' },
    { code: 'ru', label: 'Русский', short: 'RU' },
]

function initialLocale(): Locale {
    try {
        const saved = localStorage.getItem(STORAGE_KEY)
        if (saved === 'uz' || saved === 'ru') return saved
    } catch {
        // storage unavailable
    }
    return 'uz'
}

export const i18n = createI18n({
    legacy: false,
    locale: initialLocale(),
    fallbackLocale: 'uz',
    messages,
})

/** Applies a locale on this device; the auth store also saves it for the user. */
export function setLocale(locale: Locale): void {
    i18n.global.locale.value = locale
    document.documentElement.lang = locale
    try {
        localStorage.setItem(STORAGE_KEY, locale)
    } catch {
        // storage unavailable
    }
}

document.documentElement.lang = i18n.global.locale.value
