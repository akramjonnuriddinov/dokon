<!-- CustomerView.vue — one customer's debt: balance, payments, write-offs and the full ledger -->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { customersApi } from '../api'
import type { Customer, LedgerEntry, PayMethod } from '../api/types'
import AppCard from '../components/AppCard.vue'
import CustomerFormDialog from '../components/CustomerFormDialog.vue'
import MoneyInput from '../components/MoneyInput.vue'
import SaleDetailDrawer from '../components/SaleDetailDrawer.vue'
import { useAuthStore } from '../stores/auth'
import { useShiftStore } from '../stores/shift'
import { daysSince, formatPhone, telHref } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const { t } = useI18n()
const { money, date } = useFormat()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const shiftStore = useShiftStore()

const id = Number(route.params.id)
const customer = ref<Customer | null>(null)
const ledger = ref<LedgerEntry[]>([])
const loading = ref(true)
const failed = ref(false)
const saleId = ref<number | null>(null)
const editOpen = ref(false)

const payOpen = ref(false)
const payAmount = ref<number | null>(null)
const payMethod = ref<PayMethod>('cash')
const payNote = ref('')
const paying = ref(false)

const writeOffOpen = ref(false)
const writeOffAmount = ref<number | null>(null)
const writeOffReason = ref('')

async function load(): Promise<void> {
    failed.value = false
    try {
        const res = await customersApi.get(id)
        customer.value = res.customer
        ledger.value = res.ledger
    } catch (err) {
        failed.value = true
        showError(err)
    } finally {
        loading.value = false
    }
}

onMounted(load)

const sinceText = computed(() => {
    const c = customer.value
    if (!c?.debt_since || c.balance <= 0) return ''
    const days = daysSince(c.debt_since)
    return days === 0 ? t('customers.sinceToday') : t('customers.since', { days })
})

function openPay(): void {
    payAmount.value = null
    payMethod.value = 'cash'
    payNote.value = ''
    payOpen.value = true
}

async function pay(): Promise<void> {
    if (!customer.value || !payAmount.value) return
    paying.value = true
    try {
        await customersApi.pay(id, payAmount.value, payMethod.value, payNote.value.trim())
        payOpen.value = false
        ElMessage.success(t('customers.paid'))
        await load()
    } catch (err) {
        showError(err)
    } finally {
        paying.value = false
    }
}

function openWriteOff(): void {
    writeOffAmount.value = customer.value?.balance ?? null
    writeOffReason.value = ''
    writeOffOpen.value = true
}

async function writeOff(): Promise<void> {
    if (!writeOffAmount.value) return
    paying.value = true
    try {
        await customersApi.writeOff(id, writeOffAmount.value, writeOffReason.value.trim())
        writeOffOpen.value = false
        ElMessage.success(t('customers.writeOffDone'))
        await load()
    } catch (err) {
        showError(err)
    } finally {
        paying.value = false
    }
}

async function archive(): Promise<void> {
    if (!customer.value) return
    try {
        await ElMessageBox.confirm(t('customers.archiveConfirm', { name: customer.value.name }), t('common.confirm'), {
            type: 'warning',
            confirmButtonText: t('customers.archive'),
            cancelButtonText: t('common.cancel'),
        })
    } catch {
        return
    }
    try {
        await customersApi.archive(id)
        ElMessage.success(t('customers.archived'))
        router.replace('/customers')
    } catch (err) {
        showError(err)
    }
}

function entryTitle(e: LedgerEntry): string {
    const base = t(`customers.types.${e.type}`)
    if (e.type === 'payment' && e.method) return `${base} · ${t(`pay.${e.method}`)}`
    if (e.sale_id) return `${base} #${e.sale_id}`
    return base
}
</script>

<template>
    <div class="space-y-4">
        <RouterLink
            to="/customers"
            class="inline-flex items-center gap-1 text-sm text-muted hover:text-brand"
        >
            <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M15 18l-6-6 6-6" />
            </svg>
            {{ t('customers.title') }}
        </RouterLink>

        <div
            v-if="loading"
            v-loading="true"
            class="h-64"
        />
        <el-result
            v-else-if="failed || !customer"
            icon="error"
            :title="t('common.loadError')"
        >
            <template #extra>
                <el-button @click="load">{{ t('common.retry') }}</el-button>
            </template>
        </el-result>

        <template v-else>
            <section class="rounded-xl border border-line bg-white p-5 sm:p-6">
                <div class="flex flex-col gap-5 md:flex-row md:items-start md:justify-between">
                    <div class="min-w-0">
                        <h2 class="text-xl font-medium text-ink">{{ customer.name }}</h2>
                        <a
                            v-if="customer.phone"
                            :href="telHref(customer.phone)"
                            class="mt-1 inline-flex items-center gap-1.5 text-brand hover:underline"
                        >
                            <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                                <path d="M5 4h4l2 5-2.5 1.5a11 11 0 0 0 5 5L15 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2" />
                            </svg>
                            {{ formatPhone(customer.phone) }}
                        </a>
                        <p
                            v-if="customer.note"
                            class="mt-2 text-sm text-muted"
                        >
                            {{ customer.note }}
                        </p>
                    </div>
                    <div class="md:text-right">
                        <p class="text-sm text-muted">{{ t('customers.balance') }}</p>
                        <p
                            class="num mt-1 text-3xl font-semibold tracking-tight"
                            :class="customer.balance > 0 ? 'text-debt' : customer.balance < 0 ? 'text-paid' : 'text-ink'"
                        >
                            {{ money(Math.abs(customer.balance)) }}
                        </p>
                        <p class="mt-1 text-sm text-muted">
                            <template v-if="customer.balance < 0">{{ t('customers.overpaid') }}</template>
                            <template v-else>{{ sinceText }}</template>
                        </p>
                        <p
                            v-if="customer.last_payment_at"
                            class="text-xs text-muted"
                        >
                            {{ t('customers.lastPayment', { date: date(customer.last_payment_at, false) }) }}
                        </p>
                    </div>
                </div>

                <div class="mt-6 flex flex-wrap gap-2">
                    <el-button
                        type="primary"
                        class="h-12! px-6! text-base!"
                        :disabled="customer.balance <= 0"
                        @click="openPay"
                    >
                        {{ t('customers.accept') }}
                    </el-button>
                    <el-button
                        class="h-12!"
                        @click="editOpen = true"
                    >
                        {{ t('common.edit') }}
                    </el-button>
                    <el-button
                        v-if="auth.isOwner && customer.balance > 0"
                        class="h-12!"
                        @click="openWriteOff"
                    >
                        {{ t('customers.writeOff') }}
                    </el-button>
                    <el-button
                        v-if="auth.isOwner && customer.balance === 0"
                        class="h-12!"
                        type="danger"
                        plain
                        @click="archive"
                    >
                        {{ t('customers.archive') }}
                    </el-button>
                </div>
            </section>

            <AppCard
                :title="t('customers.ledger')"
                :padded="false"
            >
                <el-empty
                    v-if="ledger.length === 0"
                    :description="t('customers.ledgerEmpty')"
                />
                <ul class="divide-y divide-line">
                    <li
                        v-for="e in ledger"
                        :key="e.id"
                        class="flex items-start gap-3 px-4 py-3.5 sm:px-5"
                        :class="e.sale_id ? 'cursor-pointer hover:bg-surface' : ''"
                        @click="e.sale_id && (saleId = e.sale_id)"
                    >
                        <span
                            class="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full text-base font-semibold"
                            :class="e.amount > 0 ? 'bg-debt-soft text-debt' : 'bg-paid-soft text-paid'"
                            aria-hidden="true"
                        >{{ e.amount > 0 ? '+' : '−' }}</span>
                        <span class="min-w-0 flex-1">
                            <span class="block font-medium text-ink">{{ entryTitle(e) }}</span>
                            <span class="block text-xs text-muted">{{ date(e.created_at) }} · {{ e.user_name }}</span>
                            <span
                                v-if="e.note"
                                class="mt-1 block text-sm text-muted"
                            >{{ e.note }}</span>
                        </span>
                        <span class="shrink-0 text-right">
                            <span
                                class="num block font-semibold"
                                :class="e.amount > 0 ? 'text-debt' : 'text-paid'"
                            >{{ e.amount > 0 ? '+' : '−' }}{{ money(Math.abs(e.amount)) }}</span>
                            <span class="num block text-xs text-muted">{{ t('customers.afterBalance', { amount: money(e.balance_after) }) }}</span>
                        </span>
                    </li>
                </ul>
            </AppCard>

            <!-- Payment -->
            <el-dialog
                v-model="payOpen"
                :title="t('customers.acceptTitle')"
                width="min(460px, 94vw)"
                align-center
            >
                <p class="-mt-2 mb-4 text-sm text-muted">
                    {{ customer.name }} · {{ t('customers.balance') }}: <span class="num font-medium text-debt">{{ money(customer.balance) }}</span>
                </p>
                <label class="mb-2 block text-sm font-medium text-ink">{{ t('common.amount') }}</label>
                <MoneyInput
                    v-model="payAmount"
                    autofocus
                    @enter="pay"
                />
                <button
                    type="button"
                    class="mt-2 cursor-pointer rounded-lg bg-brand-soft px-3 py-1.5 text-sm font-medium text-brand hover:bg-brand hover:text-white"
                    @click="payAmount = customer.balance"
                >
                    {{ t('customers.full', { amount: money(customer.balance) }) }}
                </button>

                <p class="mt-5 mb-2 text-sm font-medium text-ink">{{ t('customers.method') }}</p>
                <div class="grid grid-cols-2 gap-2">
                    <button
                        v-for="m in (['cash', 'card'] as const)"
                        :key="m"
                        type="button"
                        class="h-12 cursor-pointer rounded-lg border-2 text-base font-medium transition-colors"
                        :class="payMethod === m ? 'border-brand bg-brand-soft text-brand' : 'border-line text-ink hover:border-brand'"
                        @click="payMethod = m"
                    >
                        {{ t(`pay.${m}`) }}
                    </button>
                </div>
                <p
                    v-if="payMethod === 'cash' && !shiftStore.shift"
                    class="mt-2 text-xs text-warn"
                >
                    {{ t('customers.noShiftCash') }}
                </p>

                <el-input
                    v-model="payNote"
                    class="mt-4"
                    :placeholder="`${t('common.note')} (${t('common.optional')})`"
                    maxlength="300"
                />

                <template #footer>
                    <el-button
                        type="primary"
                        class="h-12! w-full! text-base!"
                        :disabled="!payAmount"
                        :loading="paying"
                        @click="pay"
                    >
                        {{ t('customers.accept') }}<template v-if="payAmount"> — {{ money(payAmount) }}</template>
                    </el-button>
                </template>
            </el-dialog>

            <!-- Write-off (owner) -->
            <el-dialog
                v-model="writeOffOpen"
                :title="t('customers.writeOffTitle')"
                width="min(460px, 94vw)"
                align-center
            >
                <p class="-mt-2 mb-4 text-sm text-muted">{{ t('customers.writeOffText') }}</p>
                <label class="mb-2 block text-sm font-medium text-ink">{{ t('common.amount') }}</label>
                <MoneyInput v-model="writeOffAmount" />
                <label class="mt-4 mb-2 block text-sm font-medium text-ink">{{ t('common.reason') }}</label>
                <el-input
                    v-model="writeOffReason"
                    type="textarea"
                    :rows="2"
                    maxlength="300"
                />
                <template #footer>
                    <el-button @click="writeOffOpen = false">{{ t('common.cancel') }}</el-button>
                    <el-button
                        type="danger"
                        :disabled="!writeOffAmount || writeOffReason.trim().length < 3"
                        :loading="paying"
                        @click="writeOff"
                    >
                        {{ t('customers.writeOff') }}
                    </el-button>
                </template>
            </el-dialog>

            <CustomerFormDialog
                v-model="editOpen"
                :customer="customer"
                @saved="load"
            />
        </template>

        <SaleDetailDrawer
            :sale-id="saleId"
            @close="saleId = null"
            @changed="load"
        />
    </div>
</template>
