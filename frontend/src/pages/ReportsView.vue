<!-- ReportsView.vue — revenue, profit, payment mix, debts and stock health; readable on a phone -->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, ArrowRight } from '@element-plus/icons-vue'
import { reportsApi } from '../api'
import type { Period, Report, StockReport } from '../api/types'
import AppCard from '../components/AppCard.vue'
import { daysUntil, formatDate, isoDay } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const { t, locale } = useI18n()
const { money, qty } = useFormat()

const period = ref<Period>('day')
const anchor = ref(new Date())
const report = ref<Report | null>(null)
const stock = ref<StockReport | null>(null)
const loading = ref(false)

async function load(): Promise<void> {
    loading.value = true
    try {
        report.value = await reportsApi.summary(period.value, isoDay(anchor.value))
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

onMounted(async () => {
    load()
    stock.value = await reportsApi.stock().catch(() => null)
})
watch(period, () => {
    anchor.value = new Date()
    load()
})

function shift(dir: number): void {
    const d = new Date(anchor.value)
    if (period.value === 'day') d.setDate(d.getDate() + dir)
    else if (period.value === 'week') d.setDate(d.getDate() + 7 * dir)
    else d.setMonth(d.getMonth() + dir, 1)
    anchor.value = d
    load()
}

const isCurrent = computed(() => {
    const r = report.value
    if (!r) return true
    const today = isoDay()
    return r.from <= today && today <= r.to
})

const periodLabel = computed(() => {
    const r = report.value
    if (!r) return ''
    if (r.period === 'day') {
        if (r.from === isoDay()) return t('common.today')
        const y = new Date()
        y.setDate(y.getDate() - 1)
        if (r.from === isoDay(y)) return t('common.yesterday')
        return formatDate(r.from, false)
    }
    if (r.period === 'month') {
        const [yy, mm] = r.from.split('-').map(Number)
        return new Intl.DateTimeFormat(locale.value === 'ru' ? 'ru-RU' : 'uz-UZ', { month: 'long', year: 'numeric' }).format(new Date(yy, mm - 1, 1))
    }
    return `${formatDate(r.from, false)} — ${formatDate(r.to, false)}`
})

const tiles = computed(() => {
    const r = report.value
    if (!r) return []
    return [
        { label: t('reports.revenue'), value: money(r.revenue), accent: true },
        { label: t('reports.profit'), value: money(r.profit), positive: true },
        { label: t('reports.salesCount'), value: String(r.sales_count) },
        { label: t('reports.averageCheck'), value: money(r.average_check) },
    ]
})

const paymentRows = computed(() => {
    const r = report.value
    if (!r) return []
    const total = r.cash + r.card + r.debt || 1
    return [
        { key: 'cash', label: t('pay.cash'), value: r.cash, pct: Math.round((r.cash / total) * 100), bar: 'bg-paid' },
        { key: 'card', label: t('pay.card'), value: r.card, pct: Math.round((r.card / total) * 100), bar: 'bg-brand' },
        { key: 'debt', label: t('pay.debt'), value: r.debt, pct: Math.round((r.debt / total) * 100), bar: 'bg-debt' },
    ]
})

const maxDay = computed(() => Math.max(1, ...(report.value?.days.map((d) => d.revenue) ?? [1])))

function dayLabel(day: string): string {
    const [, m, d] = day.split('-')
    return period.value === 'week' ? `${d}.${m}` : String(Number(d))
}

function expiryText(day: string): string {
    const days = daysUntil(day)
    if (days < 0) return t('products.expired')
    if (days === 0) return t('products.expiresToday')
    return t('products.expiresIn', { days })
}
</script>

<template>
    <div class="space-y-6">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <el-radio-group v-model="period">
                <el-radio-button value="day">{{ t('reports.day') }}</el-radio-button>
                <el-radio-button value="week">{{ t('reports.week') }}</el-radio-button>
                <el-radio-button value="month">{{ t('reports.month') }}</el-radio-button>
            </el-radio-group>
            <div class="flex items-center gap-2">
                <el-button
                    :icon="ArrowLeft"
                    :aria-label="t('reports.prev')"
                    circle
                    @click="shift(-1)"
                />
                <span class="min-w-40 text-center font-medium text-ink first-letter:uppercase">{{ periodLabel }}</span>
                <el-button
                    :icon="ArrowRight"
                    :aria-label="t('reports.next')"
                    circle
                    :disabled="isCurrent"
                    @click="shift(1)"
                />
            </div>
        </div>

        <div
            v-loading="loading && !report"
            class="space-y-6"
        >
            <template v-if="report">
                <div class="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
                    <div
                        v-for="tile in tiles"
                        :key="tile.label"
                        class="rounded-xl border bg-white p-4 sm:p-5"
                        :class="tile.accent ? 'border-brand/40' : 'border-line'"
                    >
                        <p class="text-sm text-muted">{{ tile.label }}</p>
                        <p
                            class="num mt-2 text-xl font-semibold tracking-tight sm:text-2xl"
                            :class="tile.accent ? 'text-brand' : tile.positive ? 'text-paid' : 'text-ink'"
                        >
                            {{ tile.value }}
                        </p>
                    </div>
                </div>
                <p
                    v-if="report.cancelled_count"
                    class="-mt-3 text-sm text-muted"
                >
                    {{ t('reports.cancelled', { n: report.cancelled_count }) }}
                </p>

                <div class="grid gap-6 xl:grid-cols-2">
                    <AppCard :title="t('reports.payments')">
                        <ul class="space-y-4">
                            <li
                                v-for="row in paymentRows"
                                :key="row.key"
                            >
                                <div class="flex items-baseline justify-between text-sm">
                                    <span class="text-ink">{{ row.label }}</span>
                                    <span class="num font-medium text-ink">{{ money(row.value) }} <span class="text-muted">· {{ row.pct }}%</span></span>
                                </div>
                                <div class="mt-1.5 h-2 overflow-hidden rounded-full bg-surface">
                                    <div
                                        class="h-full rounded-full"
                                        :class="row.bar"
                                        :style="{ width: `${row.pct}%` }"
                                    />
                                </div>
                            </li>
                        </ul>
                    </AppCard>

                    <AppCard :title="t('reports.debtSection')">
                        <dl class="space-y-3 text-sm">
                            <div class="flex items-baseline justify-between">
                                <dt class="text-muted">{{ t('reports.debtTotal') }}</dt>
                                <dd class="text-right">
                                    <span class="num block text-xl font-semibold text-debt">{{ money(report.debt_total) }}</span>
                                    <RouterLink
                                        to="/customers"
                                        class="text-xs text-brand hover:underline"
                                    >{{ t('reports.debtors', { n: report.debtors }) }}</RouterLink>
                                </dd>
                            </div>
                            <div class="flex justify-between border-t border-line pt-3">
                                <dt class="text-muted">{{ t('reports.debtGiven') }}</dt>
                                <dd class="num text-debt">+{{ money(report.debt) }}</dd>
                            </div>
                            <div class="flex justify-between">
                                <dt class="text-muted">{{ t('reports.debtPaid') }}</dt>
                                <dd class="num text-paid">−{{ money(report.debt_paid_cash + report.debt_paid_card) }}</dd>
                            </div>
                            <div
                                v-if="report.debt_written_off"
                                class="flex justify-between"
                            >
                                <dt class="text-muted">{{ t('reports.writtenOff') }}</dt>
                                <dd class="num text-ink">−{{ money(report.debt_written_off) }}</dd>
                            </div>
                        </dl>
                    </AppCard>
                </div>

                <AppCard
                    v-if="report.days.length"
                    :title="t('reports.byDay')"
                >
                    <div class="flex h-48 items-end gap-1 sm:gap-2">
                        <div
                            v-for="d in report.days"
                            :key="d.date"
                            class="group flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1"
                            :title="`${formatDate(d.date, false)}: ${money(d.revenue)} · ${t('reports.profit')}: ${money(d.profit)}`"
                        >
                            <span
                                v-if="period === 'week'"
                                class="num hidden text-[11px] text-muted sm:block"
                            >{{ Math.round(d.revenue / 1000) }}k</span>
                            <div
                                class="w-full rounded-t-md bg-brand/80 transition-colors group-hover:bg-brand"
                                :style="{ height: `${Math.max(2, (d.revenue / maxDay) * 100)}%` }"
                            />
                            <span class="num text-[10px] text-muted sm:text-xs">{{ dayLabel(d.date) }}</span>
                        </div>
                    </div>
                </AppCard>

                <AppCard
                    :title="t('reports.top')"
                    :padded="false"
                >
                    <el-empty
                        v-if="report.top_products.length === 0"
                        :description="t('reports.topEmpty')"
                    />
                    <ol class="divide-y divide-line">
                        <li
                            v-for="(p, i) in report.top_products"
                            :key="p.product_id"
                            class="flex items-center gap-3 px-4 py-3 sm:px-5"
                        >
                            <span class="num w-6 shrink-0 text-sm text-muted">{{ i + 1 }}</span>
                            <span class="min-w-0 flex-1">
                                <span class="block truncate font-medium text-ink">{{ p.name }}</span>
                                <span class="num block text-xs text-muted">{{ qty(p.quantity, p.unit) }} · {{ t('reports.profit') }}: {{ money(p.profit) }}</span>
                            </span>
                            <span class="num shrink-0 font-semibold text-ink">{{ money(p.revenue) }}</span>
                        </li>
                    </ol>
                </AppCard>
            </template>
        </div>

        <template v-if="stock">
            <h2 class="pt-2 text-lg font-medium text-ink">{{ t('reports.stockTitle') }}</h2>
            <div class="grid grid-cols-2 gap-3 sm:gap-4">
                <div class="rounded-xl border border-line bg-white p-4 sm:p-5">
                    <p class="text-sm text-muted">{{ t('reports.stockValue') }} · {{ t('reports.valueCost') }}</p>
                    <p class="num mt-2 text-xl font-semibold text-ink sm:text-2xl">{{ money(stock.cost_value) }}</p>
                </div>
                <div class="rounded-xl border border-line bg-white p-4 sm:p-5">
                    <p class="text-sm text-muted">{{ t('reports.stockValue') }} · {{ t('reports.valueSell') }}</p>
                    <p class="num mt-2 text-xl font-semibold text-ink sm:text-2xl">{{ money(stock.sell_value) }}</p>
                </div>
            </div>

            <div class="grid gap-6 xl:grid-cols-3">
                <AppCard
                    :title="t('reports.low')"
                    :padded="false"
                >
                    <p
                        v-if="stock.low.length === 0"
                        class="px-5 py-6 text-sm text-muted"
                    >
                        {{ t('reports.lowEmpty') }}
                    </p>
                    <ul class="divide-y divide-line">
                        <li
                            v-for="p in stock.low"
                            :key="p.id"
                            class="flex items-center justify-between gap-3 px-4 py-2.5 text-sm sm:px-5"
                        >
                            <span class="min-w-0 truncate text-ink">{{ p.name }}</span>
                            <span
                                class="num shrink-0 font-medium"
                                :class="p.stock <= 0 ? 'text-debt' : 'text-warn'"
                            >{{ qty(p.stock, p.unit) }}</span>
                        </li>
                    </ul>
                </AppCard>

                <AppCard
                    :title="t('reports.expiring')"
                    :padded="false"
                >
                    <p
                        v-if="stock.expiring.length === 0"
                        class="px-5 py-6 text-sm text-muted"
                    >
                        {{ t('reports.expiringEmpty') }}
                    </p>
                    <ul class="divide-y divide-line">
                        <li
                            v-for="p in stock.expiring"
                            :key="p.id"
                            class="flex items-center justify-between gap-3 px-4 py-2.5 text-sm sm:px-5"
                        >
                            <span class="min-w-0">
                                <span class="block truncate text-ink">{{ p.name }}</span>
                                <span class="num block text-xs text-muted">{{ qty(p.stock, p.unit) }}</span>
                            </span>
                            <span
                                class="shrink-0 text-xs font-medium"
                                :class="daysUntil(p.expiry_date) <= 0 ? 'text-debt' : 'text-warn'"
                            >{{ expiryText(p.expiry_date) }}</span>
                        </li>
                    </ul>
                </AppCard>

                <AppCard
                    :title="t('reports.slow', { days: stock.slow_days })"
                    :padded="false"
                >
                    <p
                        v-if="stock.slow.length === 0"
                        class="px-5 py-6 text-sm text-muted"
                    >
                        {{ t('reports.slowEmpty') }}
                    </p>
                    <ul class="divide-y divide-line">
                        <li
                            v-for="p in stock.slow"
                            :key="p.id"
                            class="flex items-center justify-between gap-3 px-4 py-2.5 text-sm sm:px-5"
                        >
                            <span class="min-w-0">
                                <span class="block truncate text-ink">{{ p.name }}</span>
                                <span class="block text-xs text-muted">
                                    {{ p.last_sold_at ? t('reports.lastSold', { date: formatDate(p.last_sold_at, false) }) : t('reports.neverSold') }}
                                </span>
                            </span>
                            <span class="num shrink-0 text-right">
                                <span class="block font-medium text-ink">{{ qty(p.stock, p.unit) }}</span>
                                <span class="block text-xs text-muted">{{ money(p.stock_value) }}</span>
                            </span>
                        </li>
                    </ul>
                </AppCard>
            </div>
        </template>
    </div>
</template>
