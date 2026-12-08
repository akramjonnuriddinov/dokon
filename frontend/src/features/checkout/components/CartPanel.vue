<!-- CartPanel.vue — the basket, change calculator and the payment buttons -->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { Delete } from '@element-plus/icons-vue'
import MoneyInput from '../../../components/MoneyInput.vue'
import { useCartStore, type CartLine } from '../../../stores/cart'
import { lineTotal } from '../../../utils/format'
import { useFormat } from '../../../utils/useFormat'
import type { PayMethodChoice } from '../types'

defineProps<{ busy: boolean }>()

const emit = defineEmits<{
    pay: [method: PayMethodChoice]
    editQty: [line: CartLine]
}>()

const { t } = useI18n()
const { money, qty } = useFormat()
const cart = useCartStore()

const received = ref<number | null>(null)
const change = computed(() => (received.value === null ? null : received.value - cart.total))

watch(
    () => cart.count,
    (n) => {
        if (n === 0) received.value = null
    }
)

function step(line: CartLine, delta: number): void {
    cart.setQuantity(line.product_id, line.quantity + delta)
}

async function clear(): Promise<void> {
    try {
        await ElMessageBox.confirm(t('checkout.clearConfirm'), t('common.confirm'), {
            type: 'warning',
            confirmButtonText: t('checkout.clear'),
            cancelButtonText: t('common.cancel'),
        })
        cart.clear()
    } catch {
        // kept
    }
}
</script>

<template>
    <section class="flex min-h-0 flex-col rounded-xl border border-line bg-white">
        <header class="flex items-center justify-between gap-3 border-b border-line px-4 py-3">
            <h2 class="text-base font-medium text-ink">
                {{ t('checkout.cart') }}
                <span
                    v-if="cart.count"
                    class="ml-1 text-sm font-normal text-muted"
                >· {{ t('checkout.items', { n: cart.count }) }}</span>
            </h2>
            <button
                v-if="cart.count"
                type="button"
                class="cursor-pointer text-sm text-muted hover:text-debt"
                @click="clear"
            >
                {{ t('checkout.clear') }}
            </button>
        </header>

        <div class="min-h-0 flex-1 overflow-y-auto">
            <div
                v-if="cart.count === 0"
                class="flex h-full min-h-40 flex-col items-center justify-center px-6 py-10 text-center"
            >
                <svg class="size-12 text-line" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M4 5h2l2 10h10l2-7H7.2" />
                    <circle cx="10" cy="19" r="1.4" />
                    <circle cx="17" cy="19" r="1.4" />
                </svg>
                <p class="mt-3 font-medium text-ink">{{ t('checkout.emptyCart') }}</p>
                <p class="mt-1 text-sm text-muted">{{ t('checkout.emptyCartHint') }}</p>
            </div>

            <ul
                v-else
                class="divide-y divide-line"
            >
                <li
                    v-for="line in cart.lines"
                    :key="line.product_id"
                    class="px-4 py-3"
                >
                    <div class="flex items-start gap-2">
                        <div class="min-w-0 flex-1">
                            <p class="line-clamp-2 font-medium text-ink">{{ line.name }}</p>
                            <p class="num mt-0.5 text-xs text-muted">
                                {{ money(line.price) }} / {{ t(`units.${line.unit}`) }}
                                <span
                                    v-if="line.quantity > line.stock"
                                    class="text-warn"
                                > · {{ t('checkout.stockLeft', { stock: qty(line.stock, line.unit) }) }}</span>
                            </p>
                        </div>
                        <button
                            type="button"
                            :aria-label="t('checkout.remove')"
                            class="-mr-1 flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted hover:bg-debt-soft hover:text-debt"
                            @click="cart.remove(line.product_id)"
                        >
                            <el-icon :size="18"><Delete /></el-icon>
                        </button>
                    </div>
                    <div class="mt-2 flex items-center justify-between gap-3">
                        <div class="flex items-center rounded-lg border border-line">
                            <button
                                v-if="line.unit === 'dona'"
                                type="button"
                                class="flex size-11 cursor-pointer items-center justify-center text-xl text-ink hover:text-brand"
                                aria-label="−"
                                @click="step(line, -1)"
                            >
                                −
                            </button>
                            <button
                                type="button"
                                class="num h-11 min-w-16 cursor-pointer px-2 text-base font-semibold text-ink hover:text-brand"
                                @click="emit('editQty', line)"
                            >
                                {{ qty(line.quantity, line.unit) }}
                            </button>
                            <button
                                v-if="line.unit === 'dona'"
                                type="button"
                                class="flex size-11 cursor-pointer items-center justify-center text-xl text-ink hover:text-brand"
                                aria-label="+"
                                @click="step(line, 1)"
                            >
                                +
                            </button>
                        </div>
                        <span class="num text-base font-semibold text-ink">{{ money(lineTotal(line.price, line.quantity)) }}</span>
                    </div>
                </li>
            </ul>
        </div>

        <footer class="space-y-3 border-t border-line p-4">
            <div class="flex items-baseline justify-between">
                <span class="text-muted">{{ t('common.total') }}</span>
                <span class="num text-3xl font-semibold tracking-tight text-ink">{{ money(cart.total) }}</span>
            </div>

            <div
                v-if="cart.count"
                class="flex items-center gap-3"
            >
                <MoneyInput
                    v-model="received"
                    :placeholder="t('checkout.received')"
                    class="flex-1"
                />
                <div class="w-32 shrink-0 text-right">
                    <template v-if="change !== null">
                        <p class="text-xs text-muted">{{ change >= 0 ? t('checkout.change') : t('checkout.notEnough') }}</p>
                        <p
                            class="num text-lg font-semibold"
                            :class="change >= 0 ? 'text-paid' : 'text-debt'"
                        >
                            {{ money(Math.abs(change)) }}
                        </p>
                    </template>
                </div>
            </div>

            <div class="grid grid-cols-2 gap-2">
                <button
                    type="button"
                    :disabled="!cart.count || busy"
                    class="col-span-2 flex h-16 cursor-pointer items-center justify-center gap-2 rounded-xl bg-paid text-lg font-semibold text-white transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
                    @click="emit('pay', 'cash')"
                >
                    <svg class="size-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                        <rect x="2.5" y="6" width="19" height="12" rx="2" />
                        <circle cx="12" cy="12" r="2.5" />
                    </svg>
                    {{ t('pay.cash') }}
                </button>
                <button
                    type="button"
                    :disabled="!cart.count || busy"
                    class="flex h-14 cursor-pointer items-center justify-center rounded-xl bg-brand text-base font-medium text-white hover:bg-brand-hover disabled:cursor-not-allowed disabled:opacity-40"
                    @click="emit('pay', 'card')"
                >
                    {{ t('pay.card') }}
                </button>
                <button
                    type="button"
                    :disabled="!cart.count || busy"
                    class="flex h-14 cursor-pointer items-center justify-center rounded-xl border-2 border-debt/30 bg-debt-soft text-base font-medium text-debt hover:border-debt disabled:cursor-not-allowed disabled:opacity-40"
                    @click="emit('pay', 'debt')"
                >
                    {{ t('pay.debt') }}
                </button>
                <button
                    type="button"
                    :disabled="!cart.count || busy"
                    class="col-span-2 h-11 cursor-pointer rounded-xl border border-line text-sm font-medium text-ink hover:border-brand disabled:cursor-not-allowed disabled:opacity-40"
                    @click="emit('pay', 'mixed')"
                >
                    {{ t('pay.mixed') }}
                </button>
            </div>
        </footer>
    </section>
</template>
