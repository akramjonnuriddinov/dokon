<!-- SalesView.vue — sales by day with payment filter; open one to see or cancel it -->
<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { salesApi } from '../api'
import type { SaleRow } from '../api/types'
import AppCard from '../components/AppCard.vue'
import SaleDetailDrawer from '../components/SaleDetailDrawer.vue'
import { isoDay } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const PAGE_SIZE = 30

const { t } = useI18n()
const { money, date, time } = useFormat()

const today = isoDay()
const filters = reactive({ range: [today, today] as [string, string], payment: 'all', status: '' })
const rows = ref<SaleRow[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const openId = ref<number | null>(null)

async function load(reset = true): Promise<void> {
    if (reset) page.value = 1
    loading.value = true
    try {
        const res = await salesApi.list({
            from: filters.range?.[0] ?? today,
            to: filters.range?.[1] ?? today,
            payment: filters.payment === 'all' ? '' : filters.payment,
            status: filters.status,
            page: page.value,
            limit: PAGE_SIZE,
        })
        rows.value = reset ? res.items : [...rows.value, ...res.items]
        total.value = res.total
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

function more(): void {
    page.value++
    load(false)
}

onMounted(load)

function payments(row: SaleRow): { key: string; label: string }[] {
    const out = []
    if (row.cash_amount) out.push({ key: 'cash', label: t('pay.cash') })
    if (row.card_amount) out.push({ key: 'card', label: t('pay.card') })
    if (row.debt_amount) out.push({ key: 'debt', label: t('pay.debt') })
    return out
}

const singleDay = () => filters.range?.[0] === filters.range?.[1]
</script>

<template>
    <AppCard :padded="false">
        <template #actions>
            <div class="flex w-full flex-col gap-3 md:flex-row md:items-center">
                <el-date-picker
                    v-model="filters.range"
                    type="daterange"
                    value-format="YYYY-MM-DD"
                    format="DD.MM.YYYY"
                    :clearable="false"
                    class="w-full! md:w-72!"
                    @change="load()"
                />
                <el-select
                    v-model="filters.payment"
                    class="md:w-48!"
                    @change="load()"
                >
                    <el-option
                        value="all"
                        :label="t('sales.anyPayment')"
                    />
                    <el-option
                        value="cash"
                        :label="t('pay.cash')"
                    />
                    <el-option
                        value="card"
                        :label="t('pay.card')"
                    />
                    <el-option
                        value="debt"
                        :label="t('pay.debt')"
                    />
                </el-select>
                <el-radio-group
                    v-model="filters.status"
                    @change="load()"
                >
                    <el-radio-button value="">{{ t('common.all') }}</el-radio-button>
                    <el-radio-button value="cancelled">{{ t('sales.cancelled') }}</el-radio-button>
                </el-radio-group>
                <span class="text-sm text-muted md:ml-auto">{{ t('products.found', { n: total }) }}</span>
            </div>
        </template>

        <div v-loading="loading && rows.length === 0">
            <el-empty
                v-if="!loading && rows.length === 0"
                :description="t('sales.empty')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="row in rows"
                    :key="row.id"
                >
                    <button
                        type="button"
                        class="flex w-full cursor-pointer items-center gap-3 px-4 py-3.5 text-left hover:bg-surface sm:px-5"
                        @click="openId = row.id"
                    >
                        <span class="num w-14 shrink-0 text-sm text-muted sm:w-20">
                            {{ singleDay() ? time(row.created_at) : date(row.created_at, false) }}
                        </span>
                        <span class="min-w-0 flex-1">
                            <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                                <span class="font-medium text-ink">#{{ row.id }}</span>
                                <span
                                    v-for="p in payments(row)"
                                    :key="p.key"
                                    class="rounded-md px-1.5 py-0.5 text-[11px] font-medium"
                                    :class="p.key === 'debt' ? 'bg-debt-soft text-debt' : p.key === 'card' ? 'bg-brand-soft text-brand' : 'bg-paid-soft text-paid'"
                                >{{ p.label }}</span>
                                <span
                                    v-if="row.status === 'cancelled'"
                                    class="rounded-md bg-surface px-1.5 py-0.5 text-[11px] font-medium text-muted"
                                >{{ t('sales.cancelled') }}</span>
                            </span>
                            <span class="mt-0.5 block truncate text-xs text-muted">
                                {{ t('sales.itemsCount', { n: row.items_count }) }} · {{ row.user_name }}<template v-if="row.customer_name"> · {{ row.customer_name }}</template>
                            </span>
                        </span>
                        <span
                            class="num shrink-0 font-semibold"
                            :class="row.status === 'cancelled' ? 'text-muted line-through' : 'text-ink'"
                        >{{ money(row.total) }}</span>
                    </button>
                </li>
            </ul>
            <div
                v-if="rows.length < total"
                class="border-t border-line p-4 text-center"
            >
                <el-button
                    :loading="loading"
                    @click="more"
                >
                    {{ t('common.showMore') }}
                </el-button>
            </div>
        </div>
    </AppCard>

    <SaleDetailDrawer
        :sale-id="openId"
        @close="openId = null"
        @changed="load()"
    />
</template>
