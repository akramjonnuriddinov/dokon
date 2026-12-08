<!-- QtyDialog.vue — how much: quick chips, typed quantity, or "for N so'm" for weighed goods -->
<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Unit } from '../../../api/types'
import MoneyInput from '../../../components/MoneyInput.vue'
import { formatQty, lineTotal } from '../../../utils/format'
import { useFormat } from '../../../utils/useFormat'

const props = defineProps<{
    modelValue: boolean
    name: string
    unit: Unit
    price: number
    /** Starting quantity when editing a cart line. */
    initial?: number
}>()

const emit = defineEmits<{ 'update:modelValue': [open: boolean]; confirm: [quantity: number] }>()

const { t } = useI18n()
const { money } = useFormat()

const text = ref('')
const byAmount = ref<number | null>(null)
const inputRef = ref<HTMLInputElement>()

const weighed = computed(() => props.unit !== 'dona')
const chips = computed(() => (weighed.value ? [0.1, 0.25, 0.5, 1, 1.5, 2, 3, 5] : [1, 2, 3, 5, 6, 10, 12, 24]))

const quantity = computed(() => {
    const v = Number(text.value.replace(',', '.'))
    if (!Number.isFinite(v) || v <= 0) return 0
    return weighed.value ? Math.round(v * 1000) / 1000 : Math.floor(v)
})

watch(
    () => props.modelValue,
    async (open) => {
        if (!open) return
        text.value = props.initial ? formatQty(props.initial).replace(/\s/g, '') : ''
        byAmount.value = null
        await nextTick()
        focusInput()
    }
)

function focusInput(): void {
    inputRef.value?.focus()
    inputRef.value?.select()
}

watch(byAmount, (amount) => {
    if (amount && props.price > 0) {
        const q = Math.round((amount / props.price) * 1000) / 1000
        text.value = String(q).replace('.', ',')
    }
})

function setChip(q: number): void {
    byAmount.value = null
    text.value = String(q).replace('.', ',')
    confirm()
}

function confirm(): void {
    if (quantity.value <= 0) return
    emit('confirm', quantity.value)
    emit('update:modelValue', false)
}
</script>

<template>
    <el-dialog
        :model-value="modelValue"
        :title="name"
        width="min(440px, 94vw)"
        align-center
        @opened="focusInput"
        @update:model-value="emit('update:modelValue', $event)"
    >
        <p class="-mt-2 mb-4 text-sm text-muted">{{ money(price) }} / {{ t(`units.${unit}`) }}</p>

        <label class="mb-2 block text-sm font-medium text-ink" for="qty-input">{{ t('checkout.qtyTitle') }}</label>
        <div class="flex h-14 items-center gap-2 rounded-xl border-2 border-line px-4 focus-within:border-brand">
            <input
                id="qty-input"
                ref="inputRef"
                v-model="text"
                :inputmode="weighed ? 'decimal' : 'numeric'"
                autocomplete="off"
                class="num h-full min-w-0 flex-1 bg-transparent text-2xl font-semibold text-ink outline-none"
                placeholder="0"
                @keydown.enter.prevent="confirm"
            >
            <span class="text-lg text-muted">{{ t(`units.${unit}`) }}</span>
        </div>

        <div class="mt-3 grid grid-cols-4 gap-2">
            <button
                v-for="chip in chips"
                :key="chip"
                type="button"
                class="num h-12 cursor-pointer rounded-lg border border-line text-base font-medium text-ink hover:border-brand active:bg-brand-soft"
                @click="setChip(chip)"
            >
                {{ formatQty(chip) }}
            </button>
        </div>

        <template v-if="weighed">
            <label class="mt-5 mb-2 block text-sm font-medium text-ink">{{ t('checkout.byAmount') }}</label>
            <MoneyInput
                v-model="byAmount"
                @enter="confirm"
            />
        </template>

        <div class="mt-5 flex items-center justify-between rounded-lg bg-surface px-4 py-3">
            <span class="text-sm text-muted">{{ t('common.total') }}</span>
            <span class="num text-xl font-semibold text-ink">{{ money(lineTotal(price, quantity)) }}</span>
        </div>

        <template #footer>
            <el-button
                type="primary"
                class="h-12! w-full! text-base!"
                :disabled="quantity <= 0"
                @click="confirm"
            >
                {{ t('checkout.addToCart') }}
            </el-button>
        </template>
    </el-dialog>
</template>
