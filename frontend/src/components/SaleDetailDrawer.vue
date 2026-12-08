<!-- SaleDetailDrawer.vue — one sale: items, payment split, cancellation -->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { salesApi } from '../api'
import type { Sale } from '../api/types'
import { useAuthStore } from '../stores/auth'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const props = defineProps<{ saleId: number | null }>()
const emit = defineEmits<{ close: []; changed: [sale: Sale] }>()

const { t } = useI18n()
const { money, qty, date } = useFormat()
const auth = useAuthStore()

const sale = ref<Sale | null>(null)
const loading = ref(false)
const cancelling = ref(false)

const open = computed({
    get: () => props.saleId !== null,
    set: (v) => {
        if (!v) emit('close')
    },
})

watch(
    () => props.saleId,
    async (id) => {
        if (id === null) return
        loading.value = true
        sale.value = null
        try {
            sale.value = await salesApi.get(id)
        } catch (err) {
            showError(err)
            emit('close')
        } finally {
            loading.value = false
        }
    },
    { immediate: true }
)

const payments = computed(() => {
    const s = sale.value
    if (!s) return []
    return [
        { key: 'cash', label: t('pay.cash'), value: s.cash },
        { key: 'card', label: t('pay.card'), value: s.card },
        { key: 'debt', label: t('pay.debt'), value: s.debt },
    ].filter((p) => p.value > 0)
})

async function cancel(): Promise<void> {
    if (!sale.value) return
    let reason: string
    try {
        const res = await ElMessageBox.prompt(t('sales.cancelText'), t('sales.cancelTitle'), {
            confirmButtonText: t('sales.cancel'),
            cancelButtonText: t('common.close'),
            confirmButtonClass: 'el-button--danger',
            inputPlaceholder: t('sales.cancelReasonPlaceholder'),
            inputValidator: (v: string) => (v?.trim().length ?? 0) >= 3 || t('errors.field', { field: t('fields.reason') }),
        })
        reason = res.value.trim()
    } catch {
        return
    }
    cancelling.value = true
    try {
        sale.value = await salesApi.cancel(sale.value.id, reason)
        ElMessage.success(t('sales.cancelled'))
        emit('changed', sale.value)
    } catch (err) {
        showError(err)
    } finally {
        cancelling.value = false
    }
}
</script>

<template>
    <el-drawer
        v-model="open"
        :title="saleId ? t('sales.number', { id: saleId }) : ''"
        size="min(480px, 100vw)"
        append-to-body
    >
        <div
            v-loading="loading"
            class="min-h-40"
        >
            <template v-if="sale">
                <div class="flex flex-wrap items-center gap-2 text-sm text-muted">
                    <span>{{ date(sale.created_at) }}</span>
                    <span>·</span>
                    <span>{{ sale.user_name }}</span>
                    <el-tag
                        v-if="sale.status === 'cancelled'"
                        type="danger"
                        effect="plain"
                        class="ml-auto"
                    >
                        {{ t('sales.cancelled') }}
                    </el-tag>
                </div>

                <div
                    v-if="sale.status === 'cancelled'"
                    class="mt-4 rounded-lg bg-debt-soft px-4 py-3 text-sm text-debt"
                >
                    <p class="font-medium">{{ sale.cancel_reason }}</p>
                    <p
                        v-if="sale.cancelled_at"
                        class="mt-1 text-xs"
                    >
                        {{ t('sales.cancelledInfo', { name: sale.cancelled_by_name ?? '', time: date(sale.cancelled_at) }) }}
                    </p>
                </div>

                <ul class="mt-4 divide-y divide-line rounded-xl border border-line">
                    <li
                        v-for="item in sale.items"
                        :key="item.id"
                        class="flex items-start justify-between gap-3 px-4 py-3"
                    >
                        <span class="min-w-0">
                            <span class="block font-medium text-ink">{{ item.name }}</span>
                            <span class="num block text-xs text-muted">{{ qty(item.quantity, item.unit) }} × {{ money(item.price) }}</span>
                        </span>
                        <span class="num shrink-0 font-medium text-ink">{{ money(item.total) }}</span>
                    </li>
                </ul>

                <dl class="mt-4 space-y-2 text-sm">
                    <div class="flex justify-between text-base">
                        <dt class="font-medium text-ink">{{ t('common.total') }}</dt>
                        <dd class="num font-semibold text-ink">{{ money(sale.total) }}</dd>
                    </div>
                    <div
                        v-for="p in payments"
                        :key="p.key"
                        class="flex justify-between"
                    >
                        <dt class="text-muted">{{ p.label }}</dt>
                        <dd
                            class="num"
                            :class="p.key === 'debt' ? 'text-debt' : 'text-ink'"
                        >
                            {{ money(p.value) }}
                        </dd>
                    </div>
                    <div
                        v-if="sale.customer_id"
                        class="flex justify-between"
                    >
                        <dt class="text-muted">{{ t('sales.customer') }}</dt>
                        <dd>
                            <RouterLink
                                :to="`/customers/${sale.customer_id}`"
                                class="text-brand hover:underline"
                                @click="emit('close')"
                            >
                                {{ sale.customer_name }}
                            </RouterLink>
                        </dd>
                    </div>
                    <div
                        v-if="sale.profit !== undefined && sale.status === 'completed'"
                        class="flex justify-between border-t border-line pt-2"
                    >
                        <dt class="text-muted">{{ t('sales.profit') }}</dt>
                        <dd class="num font-medium text-paid">{{ money(sale.profit) }}</dd>
                    </div>
                </dl>

                <el-button
                    v-if="auth.isOwner && sale.status === 'completed'"
                    type="danger"
                    plain
                    class="mt-8! w-full!"
                    :loading="cancelling"
                    @click="cancel"
                >
                    {{ t('sales.cancel') }}
                </el-button>
            </template>
        </div>
    </el-drawer>
</template>
