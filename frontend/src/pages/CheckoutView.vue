<!-- CheckoutView.vue — the counter: scan or search, adjust, take payment in a tap or two -->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { productsApi, salesApi } from '../api'
import type { Product, Sale } from '../api/types'
import ProductSearch from '../components/ProductSearch.vue'
import SaleDetailDrawer from '../components/SaleDetailDrawer.vue'
import CartPanel from '../features/checkout/components/CartPanel.vue'
import PaymentDialog from '../features/checkout/components/PaymentDialog.vue'
import QtyDialog from '../features/checkout/components/QtyDialog.vue'
import ShiftGate from '../features/checkout/components/ShiftGate.vue'
import type { PayMethodChoice, Payment } from '../features/checkout/types'
import { useCartStore, type CartLine } from '../stores/cart'
import { useShiftStore } from '../stores/shift'
import { errorCode, showError } from '../utils/errors'
import { uid } from '../utils/uid'
import { useFormat } from '../utils/useFormat'

const { t } = useI18n()
const { money } = useFormat()
const cart = useCartStore()
const shiftStore = useShiftStore()

const searchRef = ref<InstanceType<typeof ProductSearch>>()
const popular = ref<Product[]>([])
const busy = ref(false)
const lastSale = ref<Sale | null>(null)
const saleDrawerId = ref<number | null>(null)
const cartOpen = ref(false)

// Quantity dialog: adding a weighed product, or editing a line.
const qtyOpen = ref(false)
const qtyTarget = ref<{ product?: Product; line?: CartLine } | null>(null)

const paymentOpen = ref(false)
const paymentMode = ref<'debt' | 'mixed'>('debt')

// One id per basket: a retried checkout (lost connection) can never sell twice.
let clientUid = uid()
watch(
    () => cart.lines,
    () => (clientUid = uid()),
    { deep: true }
)

onMounted(async () => {
    await shiftStore.refresh().catch(showError)
    popular.value = await productsApi.popular().catch(() => [])
})

const anyDialogOpen = computed(() => qtyOpen.value || paymentOpen.value || cartOpen.value || saleDrawerId.value !== null)

function focusSearch(): void {
    setTimeout(() => searchRef.value?.focus(), 50)
}

function addProduct(product: Product): void {
    if (product.unit !== 'dona') {
        qtyTarget.value = { product }
        qtyOpen.value = true
        return
    }
    cart.add(product, 1)
    if (product.stock <= 0) {
        ElMessage.warning({ message: `${product.name}: ${t('checkout.outOfStock')}`, grouping: true })
    }
}

function editQty(line: CartLine): void {
    qtyTarget.value = { line }
    qtyOpen.value = true
}

function onQty(quantity: number): void {
    const target = qtyTarget.value
    if (target?.product) cart.add(target.product, quantity)
    else if (target?.line) cart.setQuantity(target.line.product_id, quantity)
    focusSearch()
}

const qtyProps = computed(() => {
    const target = qtyTarget.value
    if (target?.product) {
        return { name: target.product.name, unit: target.product.unit, price: target.product.sell_price, initial: undefined }
    }
    if (target?.line) {
        return { name: target.line.name, unit: target.line.unit, price: target.line.price, initial: target.line.quantity }
    }
    return { name: '', unit: 'dona' as const, price: 0, initial: undefined }
})

function pay(method: PayMethodChoice): void {
    if (method === 'cash') submit({ cash: cart.total, card: 0, debt: 0, customer_id: null })
    else if (method === 'card') submit({ cash: 0, card: cart.total, debt: 0, customer_id: null })
    else {
        paymentMode.value = method
        paymentOpen.value = true
    }
}

async function submit(payment: Payment): Promise<void> {
    if (busy.value || cart.count === 0) return
    busy.value = true
    try {
        const sale = await salesApi.checkout({
            client_uid: clientUid,
            items: cart.lines.map((l) => ({ product_id: l.product_id, quantity: l.quantity })),
            total: cart.total,
            ...payment,
        })
        cart.clear()
        lastSale.value = sale
        paymentOpen.value = false
        cartOpen.value = false
        ElMessage.success({ message: t('checkout.sold', { total: money(sale.total) }), duration: 2500 })
        shiftStore.refresh().catch(() => undefined)
        focusSearch()
    } catch (err) {
        showError(err)
        if (errorCode(err) === 'total_changed') await refreshPrices()
        if (errorCode(err) === 'shift_not_open') await shiftStore.refresh().catch(() => undefined)
    } finally {
        busy.value = false
    }
}

async function refreshPrices(): Promise<void> {
    const fresh = await Promise.all(cart.lines.map((l) => productsApi.get(l.product_id).catch(() => null)))
    cart.updatePrices(fresh.filter((p): p is Product => p !== null))
}

function onNotFound(q: string): void {
    ElMessage.warning({ message: t('checkout.notFound', { q }), grouping: true })
}

function paymentLabel(sale: Sale): string {
    const parts = []
    if (sale.cash) parts.push(t('pay.cash'))
    if (sale.card) parts.push(t('pay.card'))
    if (sale.debt) parts.push(`${t('pay.debt')}: ${sale.customer_name ?? ''}`)
    return parts.join(' + ')
}
</script>

<template>
    <div
        v-if="!shiftStore.loaded"
        v-loading="true"
        class="h-64"
    />

    <ShiftGate v-else-if="!shiftStore.shift" />

    <div
        v-else
        class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_400px] xl:grid-cols-[minmax(0,1fr)_440px] xl:gap-6"
    >
        <section
            class="min-w-0 lg:pb-0"
            :class="cart.count ? 'pb-24' : ''"
        >
            <ProductSearch
                ref="searchRef"
                autofocus
                close-camera-on-weighed
                :capture-typing="!anyDialogOpen"
                @select="addProduct"
                @not-found="onNotFound"
            />

            <button
                v-if="lastSale"
                type="button"
                class="mt-3 flex w-full cursor-pointer items-center gap-3 rounded-xl border border-paid/30 bg-paid-soft px-4 py-3 text-left"
                @click="saleDrawerId = lastSale.id"
            >
                <svg class="size-5 shrink-0 text-paid" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="m5 12 5 5 9-10" />
                </svg>
                <span class="min-w-0 flex-1 text-sm">
                    <span class="font-medium text-ink">{{ t('checkout.lastSale') }} #{{ lastSale.id }}</span>
                    <span class="block truncate text-muted">{{ paymentLabel(lastSale) }}</span>
                </span>
                <span class="num shrink-0 font-semibold text-paid">{{ money(lastSale.total) }}</span>
            </button>

            <h2 class="mt-6 mb-3 text-sm font-medium text-muted">{{ t('checkout.popular') }}</h2>
            <p
                v-if="popular.length === 0"
                class="rounded-xl border border-dashed border-line bg-white px-4 py-6 text-center text-sm text-muted"
            >
                {{ t('checkout.popularEmpty') }}
            </p>
            <div
                v-else
                class="grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-4"
            >
                <button
                    v-for="p in popular"
                    :key="p.id"
                    type="button"
                    class="flex min-h-20 cursor-pointer flex-col justify-between rounded-xl border border-line bg-white p-3 text-left transition-colors hover:border-brand active:bg-brand-soft"
                    @click="addProduct(p)"
                >
                    <span class="line-clamp-2 text-sm font-medium text-ink">{{ p.name }}</span>
                    <span class="num mt-1 text-sm text-brand">
                        {{ money(p.sell_price) }}<template v-if="p.unit !== 'dona'"> / {{ t(`units.${p.unit}`) }}</template>
                    </span>
                </button>
            </div>
        </section>

        <!-- Desktop / tablet landscape: the basket is always visible -->
        <CartPanel
            class="sticky top-[96px] hidden h-[calc(100dvh-128px)] lg:flex"
            :busy="busy"
            @pay="pay"
            @edit-qty="editQty"
        />

        <!-- Phones: a summary bar above the menu opens the basket -->
        <button
            v-if="cart.count"
            type="button"
            class="fixed inset-x-3 bottom-[calc(72px+env(safe-area-inset-bottom))] z-20 flex h-16 cursor-pointer items-center gap-3 rounded-2xl bg-brand px-5 text-white shadow-lg lg:hidden"
            @click="cartOpen = true"
        >
            <span class="flex size-8 items-center justify-center rounded-full bg-white/20 text-sm font-semibold">{{ cart.count }}</span>
            <span class="num flex-1 text-left text-xl font-semibold">{{ money(cart.total) }}</span>
            <span class="text-base font-medium">{{ t('checkout.pay') }} →</span>
        </button>
        <el-drawer
            v-model="cartOpen"
            direction="btt"
            size="92%"
            :with-header="false"
            class="lg:hidden"
            body-class="p-0!"
        >
            <CartPanel
                class="h-full rounded-none! border-0!"
                :busy="busy"
                @pay="pay"
                @edit-qty="editQty"
            />
        </el-drawer>

        <QtyDialog
            v-model="qtyOpen"
            v-bind="qtyProps"
            @confirm="onQty"
            @closed="focusSearch"
        />
        <PaymentDialog
            v-model="paymentOpen"
            :mode="paymentMode"
            :total="cart.total"
            :busy="busy"
            @confirm="submit"
        />
        <SaleDetailDrawer
            :sale-id="saleDrawerId"
            @close="saleDrawerId = null"
        />
    </div>
</template>
