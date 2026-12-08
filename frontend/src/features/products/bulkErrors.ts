import type { BulkResult } from '../../api/types'
import { i18n } from '../../i18n'

/** "Nomi" / "Bu shtrix-kod … mahsulotida bor" for one failed bulk row. */
export function bulkErrorText(e: BulkResult['errors'][number]): string {
    const { t, te } = i18n.global
    if (e.code === 'validation' && e.field && te(`fields.${e.field}`)) {
        return t('errors.field', { field: t(`fields.${e.field}`) })
    }
    return te(`errors.${e.code}`) ? t(`errors.${e.code}`, { name: '', ...e.params }) : t('errors.internal')
}
