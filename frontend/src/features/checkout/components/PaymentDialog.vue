<!-- PaymentDialog.vue — debt sale (choose customer) or a mixed cash/card/debt payment -->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Customer } from '../../../api/types'
import MoneyInput from '../../../components/MoneyInput.vue'
import CustomerPicker from './CustomerPicker.vue'
import { useFormat } from '../../../utils/useFormat'
import type { Payment } from '../types'

const props = defineProps<{ modelValue: boolean; mode: 'debt' | 'mixed'; total: number; busy: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; confirm: [payment: Payment] }>()

const { t } = useI18n()
const { money } = useFormat()

const cash = ref<number | null>(null)
const card = ref<number | null>(null)
const customer = ref<Customer | null>(null)
// Frozen on open: the cart empties while the dialog animates closed.
const amount = ref(0)

watch(
    () => props.modelValue,
    (open) => {
        if (!open) return
        amount.value = props.total
        cash.value = null
        card.value = null
        customer.value = null
    }
)

const debt = computed(() => (props.mode === 'debt' ? amount.value : amount.value - (cash.value ?? 0) - (card.value ?? 0)))
const overpaid = computed(() => debt.value < 0)
const needsCustomer = computed(() => debt.value > 0)
const canConfirm = computed(() => !overpaid.value && (!needsCustomer.value || customer.value !== null))

function confirm(): void {
    if (!canConfirm.value) return
    emit('confirm', {
        cash: props.mode === 'debt' ? 0 : (cash.value ?? 0),
        card: props.mode === 'debt' ? 0 : (card.value ?? 0),
        debt: debt.value,
        customer_id: needsCustomer.value ? (customer.value?.id ?? null) : null,
    })
}
</script>

<template>
    <el-dialog
        :model-value="modelValue"
        :title="mode === 'debt' ? t('checkout.debtTitle') : t('checkout.mixedTitle')"
        width="min(520px, 96vw)"
        align-center
        @update:model-value="emit('update:modelValue', $event)"
    >
        <div class="-mt-2 mb-4 flex items-baseline justify-between rounded-lg bg-surface px-4 py-3">
            <span class="text-sm text-muted">{{ t('common.total') }}</span>
            <span class="num text-2xl font-semibold text-ink">{{ money(amount) }}</span>
        </div>

        <template v-if="mode === 'mixed'">
            <div class="grid gap-3 sm:grid-cols-2">
                <label class="block">
                    <span class="mb-1.5 block text-sm font-medium text-ink">{{ t('pay.cash') }}</span>
                    <MoneyInput
                        v-model="cash"
                        autofocus
                    />
                </label>
                <label class="block">
                    <span class="mb-1.5 block text-sm font-medium text-ink">{{ t('pay.card') }}</span>
                    <MoneyInput v-model="card" />
                </label>
            </div>
            <div
                class="mt-3 flex items-center justify-between rounded-lg px-4 py-3"
                :class="overpaid ? 'bg-debt-soft' : debt > 0 ? 'bg-warn-soft' : 'bg-paid-soft'"
            >
                <span
                    class="text-sm"
                    :class="overpaid ? 'text-debt' : 'text-ink'"
                >
                    {{ overpaid ? t('checkout.wrongSum') : `${t('pay.debt')} · ${t('checkout.remaining')}` }}
                </span>
                <span
                    v-if="!overpaid"
                    class="num font-semibold"
                    :class="debt > 0 ? 'text-debt' : 'text-paid'"
                >{{ money(debt) }}</span>
            </div>
        </template>

        <div
            v-if="needsCustomer"
            class="mt-4"
        >
            <p class="mb-2 text-sm font-medium text-ink">{{ t('checkout.chooseCustomer') }}</p>
            <CustomerPicker v-model="customer" />
            <p
                v-if="customer && customer.balance > 0"
                class="mt-2 text-sm text-muted"
            >
                {{ customer.name }} — {{ t('checkout.currentDebt', { amount: money(customer.balance) }) }}
            </p>
        </div>

        <template #footer>
            <el-button
                type="primary"
                class="h-14! w-full! text-base! font-semibold!"
                :disabled="!canConfirm"
                :loading="busy"
                @click="confirm"
            >
                {{ needsCustomer && !customer ? t('checkout.debtNeedsCustomer') : t('checkout.confirm', { total: money(amount) }) }}
            </el-button>
        </template>
    </el-dialog>
</template>
