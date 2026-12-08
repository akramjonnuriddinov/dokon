import { useI18n } from 'vue-i18n'
import type { Locale, Unit } from '../api/types'
import { formatDate, formatMoney, formatQty, formatTime } from './format'

/** Locale-aware formatters for templates. */
export function useFormat() {
    const { locale, t } = useI18n()
    const current = () => locale.value as Locale

    return {
        money: (value: number) => formatMoney(value, current()),
        qty: (value: number, unit: Unit) => `${formatQty(value)} ${t(`units.${unit}`)}`,
        date: (iso: string, withTime = true) => formatDate(iso, withTime),
        time: (iso: string) => formatTime(iso),
    }
}
