<!-- CustomersView.vue — the debt book: who owes how much and for how long -->
<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { Plus, Search } from '@element-plus/icons-vue'
import { customersApi } from '../api'
import type { Customer } from '../api/types'
import AppCard from '../components/AppCard.vue'
import CustomerFormDialog from '../components/CustomerFormDialog.vue'
import { daysSince, formatPhone } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const PAGE_SIZE = 30

const { t } = useI18n()
const { money } = useFormat()
const router = useRouter()

const filters = reactive({ q: '', sort: 'amount', debtors: true })
const rows = ref<Customer[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const formOpen = ref(false)
const totals = ref<{ debt_total: number; debtors: number } | null>(null)
let timer: ReturnType<typeof setTimeout> | undefined

async function load(reset = true): Promise<void> {
    if (reset) page.value = 1
    loading.value = true
    try {
        const res = await customersApi.list({
            q: filters.q.trim(),
            sort: filters.sort,
            debtors: filters.debtors ? 1 : undefined,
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

async function loadTotals(): Promise<void> {
    totals.value = await customersApi.summary().catch(() => null)
}

onMounted(() => {
    load()
    loadTotals()
})

watch(
    () => filters.q,
    () => {
        clearTimeout(timer)
        timer = setTimeout(() => load(), 250)
    }
)

function since(c: Customer): string {
    if (!c.debt_since || c.balance <= 0) return ''
    const days = daysSince(c.debt_since)
    return days === 0 ? t('customers.sinceToday') : t('customers.since', { days })
}

function created(c: Customer): void {
    router.push(`/customers/${c.id}`)
}
</script>

<template>
    <div class="space-y-4">
        <div
            v-if="totals"
            class="flex items-center justify-between rounded-xl border border-debt/20 bg-white px-5 py-4"
        >
            <div>
                <p class="text-sm text-muted">{{ t('customers.totalDebt') }}</p>
                <p class="num mt-1 text-2xl font-semibold tracking-tight text-debt sm:text-3xl">{{ money(totals.debt_total) }}</p>
            </div>
            <p class="text-sm text-muted">{{ t('customers.debtors', { n: totals.debtors }) }}</p>
        </div>

        <AppCard :padded="false">
            <template #actions>
                <div class="flex w-full flex-col gap-3 lg:flex-row lg:items-center">
                    <el-input
                        v-model="filters.q"
                        :placeholder="t('customers.search')"
                        :prefix-icon="Search"
                        clearable
                        class="lg:max-w-72"
                    />
                    <el-radio-group
                        v-model="filters.sort"
                        @change="load()"
                    >
                        <el-radio-button value="amount">{{ t('customers.sortAmount') }}</el-radio-button>
                        <el-radio-button value="age">{{ t('customers.sortAge') }}</el-radio-button>
                        <el-radio-button value="name">{{ t('customers.sortName') }}</el-radio-button>
                    </el-radio-group>
                    <el-checkbox
                        v-model="filters.debtors"
                        :label="t('customers.debtorsOnly')"
                        @change="load()"
                    />
                    <el-button
                        type="primary"
                        :icon="Plus"
                        class="lg:ml-auto"
                        @click="formOpen = true"
                    >
                        {{ t('customers.new') }}
                    </el-button>
                </div>
            </template>

            <div v-loading="loading && rows.length === 0">
                <el-empty
                    v-if="!loading && rows.length === 0"
                    :description="filters.debtors ? t('customers.emptyDebtors') : t('customers.empty')"
                />
                <ul class="divide-y divide-line">
                    <li
                        v-for="c in rows"
                        :key="c.id"
                    >
                        <RouterLink
                            :to="`/customers/${c.id}`"
                            class="flex items-center gap-3 px-4 py-4 hover:bg-surface sm:px-5"
                        >
                            <span class="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-base font-semibold text-brand uppercase">
                                {{ c.name.slice(0, 1) }}
                            </span>
                            <span class="min-w-0 flex-1">
                                <span class="block truncate font-medium text-ink">{{ c.name }}</span>
                                <span class="block truncate text-xs text-muted">
                                    {{ formatPhone(c.phone) }}<template v-if="c.phone && since(c)"> · </template>{{ since(c) }}
                                </span>
                            </span>
                            <span class="shrink-0 text-right">
                                <span
                                    v-if="c.balance > 0"
                                    class="num block text-lg font-semibold text-debt"
                                >{{ money(c.balance) }}</span>
                                <span
                                    v-else-if="c.balance < 0"
                                    class="block text-sm text-paid"
                                >{{ t('customers.overpaid') }}: {{ money(-c.balance) }}</span>
                                <span
                                    v-else
                                    class="block text-sm text-muted"
                                >{{ t('customers.noDebt') }}</span>
                            </span>
                        </RouterLink>
                    </li>
                </ul>
                <div
                    v-if="rows.length < total"
                    class="border-t border-line p-4 text-center"
                >
                    <el-button
                        :loading="loading"
                        @click="page++, load(false)"
                    >
                        {{ t('common.showMore') }}
                    </el-button>
                </div>
            </div>
        </AppCard>

        <CustomerFormDialog
            v-model="formOpen"
            :initial-name="filters.q"
            @saved="created"
        />
    </div>
</template>
