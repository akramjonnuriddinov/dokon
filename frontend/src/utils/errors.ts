import { ElMessage } from 'element-plus'
import { ApiError } from '../api/http'
import { i18n } from '../i18n'
import { formatMoney } from './format'
import type { Locale } from '../api/types'

const MONEY_PARAMS = ['total', 'balance', 'amount']

/** Turns any error into a translated, human sentence. */
export function errorMessage(err: unknown): string {
    const { t, te, locale } = i18n.global
    if (!(err instanceof ApiError)) return t('errors.internal')

    const params: Record<string, unknown> = { ...err.params }
    for (const key of MONEY_PARAMS) {
        if (typeof params[key] === 'number') {
            params[key] = formatMoney(params[key] as number, locale.value as Locale)
        }
    }

    const field = Object.keys(err.fields)[0]
    if (err.code === 'validation' && field && te(`fields.${field}`)) {
        return t('errors.field', { field: t(`fields.${field}`) })
    }
    return te(`errors.${err.code}`) ? t(`errors.${err.code}`, params) : t('errors.internal')
}

export function showError(err: unknown): void {
    ElMessage.error({ message: errorMessage(err), grouping: true })
}

export function errorCode(err: unknown): string | null {
    return err instanceof ApiError ? err.code : null
}
