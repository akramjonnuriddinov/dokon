<!-- ShiftView.vue — the open shift's drawer, cash in/out, closing with a count; history for the owner -->
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { shiftsApi } from '../api'
import type { Shift } from '../api/types'
import AppCard from '../components/AppCard.vue'
import MoneyInput from '../components/MoneyInput.vue'
import ShiftGate from '../features/checkout/components/ShiftGate.vue'
import ShiftSummary from '../features/shift/components/ShiftSummary.vue'
import { useAuthStore } from '../stores/auth'
import { useShiftStore } from '../stores/shift'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const { t } = useI18n()
const { money, date, time } = useFormat()
const auth = useAuthStore()
const shiftStore = useShiftStore()

const loading = ref(true)
const busy = ref(false)

const cashOpen = ref(false)
const cashType = ref<'in' | 'out'>('out')
const cashAmount = ref<number | null>(null)
const cashNote = ref('')

const closeOpen = ref(false)
const counted = ref<number | null>(null)
const closeNote = ref('')
const closedShift = ref<Shift | null>(null)

const history = ref<Shift[]>([])
const historyTotal = ref(0)
const historyPage = ref(1)
const detail = ref<Shift | null>(null)

async function load(): Promise<void> {
    try {
        await shiftStore.refresh()
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

async function loadHistory(reset = true): Promise<void> {
    if (!auth.isOwner) return
    if (reset) historyPage.value = 1
    try {
        const res = await shiftsApi.list({ page: historyPage.value, limit: 15 })
        history.value = reset ? res.items : [...history.value, ...res.items]
        historyTotal.value = res.total
    } catch (err) {
        showError(err)
    }
}

onMounted(() => {
    load()
    loadHistory()
})

function openCash(type: 'in' | 'out'): void {
    cashType.value = type
    cashAmount.value = null
    cashNote.value = ''
    cashOpen.value = true
}

async function saveCash(): Promise<void> {
    if (!cashAmount.value || !cashNote.value.trim()) return
    busy.value = true
    try {
        await shiftStore.cash(cashType.value, cashAmount.value, cashNote.value.trim())
        cashOpen.value = false
        ElMessage.success(t('common.saved'))
    } catch (err) {
        showError(err)
    } finally {
        busy.value = false
    }
}

function openClose(): void {
    counted.value = null
    closeNote.value = ''
    closeOpen.value = true
}

async function close(): Promise<void> {
    if (counted.value === null) return
    busy.value = true
    try {
        closedShift.value = await shiftStore.close(counted.value, closeNote.value.trim())
        closeOpen.value = false
        loadHistory()
    } catch (err) {
        showError(err)
    } finally {
        busy.value = false
    }
}

async function openDetail(s: Shift): Promise<void> {
    try {
        detail.value = await shiftsApi.get(s.id)
    } catch (err) {
        showError(err)
    }
}
</script>

<template>
    <div class="space-y-6">
        <div
            v-if="loading"
            v-loading="true"
            class="h-64"
        />

        <ShiftGate v-else-if="!shiftStore.shift" />

        <AppCard
            v-else
            :title="t('shift.current')"
        >
            <template #actions>
                <span class="text-sm text-muted">{{ t('shift.openedBy', { name: shiftStore.shift.opened_by_name, time: date(shiftStore.shift.opened_at) }) }}</span>
            </template>

            <div class="mb-5 flex flex-col gap-4 rounded-xl bg-brand-soft p-5 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <p class="text-sm text-brand">{{ t('shift.expected') }}</p>
                    <p class="num mt-1 text-3xl font-semibold tracking-tight text-ink">{{ money(shiftStore.shift.expected_cash) }}</p>
                </div>
                <div class="grid grid-cols-2 gap-2 sm:flex">
                    <el-button
                        class="h-12!"
                        @click="openCash('in')"
                    >
                        + {{ t('shift.addCash') }}
                    </el-button>
                    <el-button
                        class="h-12!"
                        @click="openCash('out')"
                    >
                        − {{ t('shift.takeCash') }}
                    </el-button>
                    <el-button
                        type="primary"
                        class="col-span-2 h-12! sm:ml-0!"
                        @click="openClose"
                    >
                        {{ t('shift.close') }}
                    </el-button>
                </div>
            </div>

            <ShiftSummary :shift="shiftStore.shift" />

            <template v-if="shiftStore.shift.movements?.length">
                <h3 class="mt-6 mb-2 text-sm font-medium text-ink">{{ t('shift.movements') }}</h3>
                <ul class="divide-y divide-line rounded-xl border border-line">
                    <li
                        v-for="m in shiftStore.shift.movements"
                        :key="m.id"
                        class="flex items-center justify-between gap-3 px-4 py-3 text-sm"
                    >
                        <span class="min-w-0">
                            <span class="block text-ink">{{ m.note }}</span>
                            <span class="block text-xs text-muted">{{ time(m.created_at) }} · {{ m.user_name }}</span>
                        </span>
                        <span
                            class="num shrink-0 font-medium"
                            :class="m.type === 'in' ? 'text-paid' : 'text-debt'"
                        >{{ m.type === 'in' ? '+' : '−' }}{{ money(m.amount) }}</span>
                    </li>
                </ul>
            </template>
        </AppCard>

        <AppCard
            v-if="auth.isOwner"
            :title="t('shift.history')"
            :padded="false"
        >
            <el-empty
                v-if="history.length === 0"
                :description="t('shift.historyEmpty')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="s in history"
                    :key="s.id"
                >
                    <button
                        type="button"
                        class="flex w-full cursor-pointer items-center gap-3 px-4 py-3.5 text-left hover:bg-surface sm:px-5"
                        @click="openDetail(s)"
                    >
                        <span class="min-w-0 flex-1">
                            <span class="block font-medium text-ink">{{ date(s.opened_at, false) }} · {{ s.opened_by_name }}</span>
                            <span class="block text-xs text-muted">
                                {{ t('shift.duration', { from: time(s.opened_at), to: s.closed_at ? time(s.closed_at) : t('shift.openNow') }) }} ·
                                {{ t('shift.salesTotal') }}: {{ money(s.totals.sales_total) }}
                            </span>
                        </span>
                        <span
                            v-if="s.difference !== null"
                            class="num shrink-0 rounded-md px-2 py-1 text-sm font-medium"
                            :class="s.difference < 0 ? 'bg-debt-soft text-debt' : s.difference > 0 ? 'bg-warn-soft text-warn' : 'bg-paid-soft text-paid'"
                        >
                            {{ s.difference === 0 ? t('shift.exact') : `${s.difference > 0 ? '+' : '−'}${money(Math.abs(s.difference))}` }}
                        </span>
                        <span
                            v-else
                            class="shrink-0 rounded-md bg-paid-soft px-2 py-1 text-sm text-paid"
                        >{{ t('shift.openNow') }}</span>
                    </button>
                </li>
            </ul>
            <div
                v-if="history.length < historyTotal"
                class="border-t border-line p-4 text-center"
            >
                <el-button @click="historyPage++, loadHistory(false)">{{ t('common.showMore') }}</el-button>
            </div>
        </AppCard>

        <!-- Cash in / out -->
        <el-dialog
            v-model="cashOpen"
            :title="cashType === 'in' ? t('shift.addCashTitle') : t('shift.takeCashTitle')"
            width="min(440px, 94vw)"
            align-center
        >
            <label class="mb-2 block text-sm font-medium text-ink">{{ t('common.amount') }}</label>
            <MoneyInput
                v-model="cashAmount"
                autofocus
            />
            <label class="mt-4 mb-2 block text-sm font-medium text-ink">{{ t('common.reason') }}</label>
            <el-input
                v-model="cashNote"
                :placeholder="t('shift.cashNotePlaceholder')"
                maxlength="200"
                @keydown.enter.prevent="saveCash"
            />
            <template #footer>
                <el-button @click="cashOpen = false">{{ t('common.cancel') }}</el-button>
                <el-button
                    type="primary"
                    :loading="busy"
                    :disabled="!cashAmount || !cashNote.trim()"
                    @click="saveCash"
                >
                    {{ t('common.save') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Close: the seller counts first, then sees the result -->
        <el-dialog
            v-model="closeOpen"
            :title="t('shift.closeTitle')"
            width="min(440px, 94vw)"
            align-center
        >
            <p class="-mt-2 mb-4 text-sm text-muted">{{ t('shift.closeText') }}</p>
            <label class="mb-2 block text-sm font-medium text-ink">{{ t('shift.counted') }}</label>
            <MoneyInput
                v-model="counted"
                autofocus
                @enter="close"
            />
            <el-input
                v-model="closeNote"
                class="mt-3"
                :placeholder="`${t('common.note')} (${t('common.optional')})`"
                maxlength="300"
            />
            <template #footer>
                <el-button
                    type="primary"
                    class="h-12! w-full! text-base!"
                    :loading="busy"
                    :disabled="counted === null"
                    @click="close"
                >
                    {{ t('shift.close') }}
                </el-button>
            </template>
        </el-dialog>

        <el-dialog
            :model-value="closedShift !== null"
            :title="t('shift.closedResult')"
            width="min(640px, 96vw)"
            align-center
            @update:model-value="closedShift = null"
        >
            <ShiftSummary
                v-if="closedShift"
                :shift="closedShift"
            />
            <template #footer>
                <el-button
                    type="primary"
                    @click="closedShift = null"
                >
                    {{ t('common.close') }}
                </el-button>
            </template>
        </el-dialog>

        <el-drawer
            :model-value="detail !== null"
            :title="detail ? `${date(detail.opened_at, false)} · ${detail.opened_by_name}` : ''"
            size="min(640px, 100vw)"
            @update:model-value="detail = null"
        >
            <template v-if="detail">
                <p class="mb-4 text-sm text-muted">
                    {{ t('shift.openedBy', { name: detail.opened_by_name, time: date(detail.opened_at) }) }}
                    <template v-if="detail.closed_at && detail.closed_by_name">
                        <br>{{ t('shift.closedBy', { name: detail.closed_by_name, time: date(detail.closed_at) }) }}
                    </template>
                </p>
                <ShiftSummary :shift="detail" />
                <p
                    v-if="detail.note"
                    class="mt-4 rounded-lg bg-surface px-4 py-3 text-sm text-ink"
                >
                    {{ detail.note }}
                </p>
            </template>
        </el-drawer>
    </div>
</template>
