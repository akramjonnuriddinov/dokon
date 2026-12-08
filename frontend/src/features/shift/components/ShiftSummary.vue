<!-- ShiftSummary.vue — where the drawer money came from, and the expected/counted result -->
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Shift } from '../../../api/types'
import { useFormat } from '../../../utils/useFormat'

const props = defineProps<{ shift: Shift }>()

const { t } = useI18n()
const { money } = useFormat()

const cashRows = computed(() => {
    const s = props.shift.totals
    return [
        { label: t('shift.openingShort'), value: props.shift.opening_cash, sign: '' },
        { label: t('shift.cashSales'), value: s.cash_sales, sign: '+' },
        { label: t('shift.debtPaymentsCash'), value: s.cash_debt_payments, sign: '+' },
        { label: t('shift.cashIn'), value: s.cash_in, sign: '+' },
        { label: t('shift.cashOut'), value: s.cash_out, sign: '−' },
    ]
})

const otherRows = computed(() => {
    const s = props.shift.totals
    return [
        { label: t('shift.salesCount'), value: String(s.sales_count) },
        { label: t('shift.salesTotal'), value: money(s.sales_total) },
        { label: t('shift.cardSales'), value: money(s.card_sales) },
        { label: t('shift.debtSales'), value: money(s.debt_sales) },
        { label: t('shift.debtPaymentsCard'), value: money(s.card_debt_payments) },
    ]
})
</script>

<template>
    <div class="grid gap-4 md:grid-cols-2">
        <div class="rounded-xl border border-line p-4">
            <dl class="space-y-2 text-sm">
                <div
                    v-for="row in cashRows"
                    :key="row.label"
                    class="flex justify-between gap-3"
                >
                    <dt class="text-muted">{{ row.label }}</dt>
                    <dd class="num text-ink">{{ row.sign }} {{ money(row.value) }}</dd>
                </div>
                <div class="flex justify-between gap-3 border-t border-line pt-3 text-base">
                    <dt class="font-medium text-ink">{{ t('shift.expected') }}</dt>
                    <dd class="num font-semibold text-ink">{{ money(shift.expected_cash) }}</dd>
                </div>
                <template v-if="shift.counted_cash !== null && shift.difference !== null">
                    <div class="flex justify-between gap-3 text-base">
                        <dt class="text-muted">{{ t('shift.counted') }}</dt>
                        <dd class="num font-semibold text-ink">{{ money(shift.counted_cash) }}</dd>
                    </div>
                    <div
                        class="flex justify-between gap-3 rounded-lg px-3 py-2 text-base"
                        :class="shift.difference < 0 ? 'bg-debt-soft text-debt' : shift.difference > 0 ? 'bg-warn-soft text-warn' : 'bg-paid-soft text-paid'"
                    >
                        <dt class="font-medium">
                            {{ shift.difference < 0 ? t('shift.short') : shift.difference > 0 ? t('shift.surplus') : t('shift.exact') }}
                        </dt>
                        <dd class="num font-semibold">{{ money(Math.abs(shift.difference)) }}</dd>
                    </div>
                </template>
            </dl>
            <p class="mt-3 text-xs leading-5 text-muted">{{ t('shift.expectedHint') }}</p>
        </div>
        <div class="rounded-xl border border-line p-4">
            <dl class="space-y-2 text-sm">
                <div
                    v-for="row in otherRows"
                    :key="row.label"
                    class="flex justify-between gap-3"
                >
                    <dt class="text-muted">{{ row.label }}</dt>
                    <dd class="num text-ink">{{ row.value }}</dd>
                </div>
            </dl>
        </div>
    </div>
</template>
