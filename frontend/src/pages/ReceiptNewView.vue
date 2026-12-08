<!-- ReceiptNewView.vue — record incoming goods: scan, type quantities, (owner) purchase prices -->
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete } from '@element-plus/icons-vue'
import { receiptsApi } from '../api'
import type { Product, Unit } from '../api/types'
import AppCard from '../components/AppCard.vue'
import MoneyInput from '../components/MoneyInput.vue'
import ProductFormDialog from '../components/ProductFormDialog.vue'
import ProductSearch from '../components/ProductSearch.vue'
import { useAuthStore } from '../stores/auth'
import { useShopStore } from '../stores/shop'
import { lineTotal } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

interface Line {
    product_id: number
    name: string
    unit: Unit
    quantity: number
    cost_price: number | null
    sell_price: number | null
    original_sell: number
    expiry_date: string | null
}

const { t } = useI18n()
const { money } = useFormat()
const router = useRouter()
const auth = useAuthStore()
const shop = useShopStore()

const form = reactive({ supplier: '', note: '' })
const lines = ref<Line[]>([])
const suppliers = ref<string[]>([])
const saving = ref(false)
let saved = false

const createOpen = ref(false)
const createBarcode = ref('')
const createName = ref('')

onMounted(async () => {
    suppliers.value = await receiptsApi.suppliers().catch(() => [])
})

function querySuppliers(q: string, cb: (items: { value: string }[]) => void): void {
    const needle = q.trim().toLowerCase()
    cb(suppliers.value.filter((s) => s.toLowerCase().includes(needle)).map((value) => ({ value })))
}

function add(p: Product): void {
    const existing = lines.value.find((l) => l.product_id === p.id)
    if (existing) {
        existing.quantity += 1
        lines.value = [existing, ...lines.value.filter((l) => l !== existing)]
        return
    }
    lines.value.unshift({
        product_id: p.id,
        name: p.name,
        unit: p.unit,
        quantity: 1,
        cost_price: p.cost_price ?? null,
        sell_price: p.sell_price,
        original_sell: p.sell_price,
        expiry_date: null,
    })
}

const searchRef = ref<InstanceType<typeof ProductSearch>>()

async function notFound(q: string): Promise<void> {
    if (!auth.isOwner) return
    searchRef.value?.closeCamera()
    try {
        await ElMessageBox.confirm(t('receipts.notFoundCreate', { q }), t('common.confirm'), {
            confirmButtonText: t('receipts.create'),
            cancelButtonText: t('common.cancel'),
        })
    } catch {
        return
    }
    const isCode = /^[0-9A-Za-z\-.]{4,64}$/.test(q) && /\d/.test(q)
    createBarcode.value = isCode ? q : ''
    createName.value = isCode ? '' : q
    createOpen.value = true
}

const total = computed(() => lines.value.reduce((s, l) => s + lineTotal(l.cost_price ?? 0, l.quantity || 0), 0))

async function save(): Promise<void> {
    if (lines.value.length === 0) {
        ElMessage.warning(t('receipts.noItems'))
        return
    }
    saving.value = true
    try {
        await receiptsApi.create({
            supplier: form.supplier.trim(),
            note: form.note.trim(),
            items: lines.value.map((l) => ({
                product_id: l.product_id,
                quantity: l.quantity,
                ...(auth.isOwner
                    ? {
                          cost_price: l.cost_price,
                          sell_price: l.sell_price !== l.original_sell ? l.sell_price : null,
                      }
                    : {}),
                expiry_date: l.expiry_date,
            })),
        })
        saved = true
        ElMessage.success(t('receipts.saved'))
        shop.refreshAlerts()
        router.push('/receipts')
    } catch (err) {
        showError(err)
    } finally {
        saving.value = false
    }
}

onBeforeRouteLeave(async () => {
    if (saved || lines.value.length === 0) return true
    try {
        await ElMessageBox.confirm(t('products.unsaved'), t('common.confirm'), {
            type: 'warning',
            confirmButtonText: t('common.yes'),
            cancelButtonText: t('common.no'),
        })
        return true
    } catch {
        return false
    }
})
</script>

<template>
    <div class="space-y-4">
        <RouterLink
            to="/receipts"
            class="inline-flex items-center gap-1 text-sm text-muted hover:text-brand"
        >
            <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M15 18l-6-6 6-6" />
            </svg>
            {{ t('nav.receipts') }}
        </RouterLink>

        <AppCard>
            <div class="grid gap-4 md:grid-cols-2">
                <label class="block">
                    <span class="mb-1.5 block text-sm font-medium text-ink">{{ t('receipts.supplier') }} <span class="font-normal text-muted">({{ t('common.optional') }})</span></span>
                    <el-autocomplete
                        v-model="form.supplier"
                        :fetch-suggestions="querySuppliers"
                        :placeholder="t('receipts.supplierPlaceholder')"
                        class="w-full!"
                        maxlength="120"
                    />
                </label>
                <label class="block">
                    <span class="mb-1.5 block text-sm font-medium text-ink">{{ t('receipts.note') }} <span class="font-normal text-muted">({{ t('common.optional') }})</span></span>
                    <el-input
                        v-model="form.note"
                        maxlength="500"
                    />
                </label>
            </div>
            <p class="mt-4 text-sm text-muted">{{ auth.isOwner ? t('receipts.costHint') : t('receipts.sellerHint') }}</p>
            <div class="mt-3">
                <ProductSearch
                    ref="searchRef"
                    :placeholder="t('receipts.addProduct')"
                    autofocus
                    @select="add"
                    @not-found="notFound"
                />
            </div>
        </AppCard>

        <AppCard :padded="false">
            <el-empty
                v-if="lines.length === 0"
                :description="t('receipts.noItems')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="l in lines"
                    :key="l.product_id"
                    class="grid gap-3 px-4 py-4 sm:px-5 lg:grid-cols-[minmax(0,1fr)_150px_150px_150px_150px_40px] lg:items-end"
                >
                    <div class="flex min-w-0 items-start justify-between gap-2 lg:block lg:self-center">
                        <p class="font-medium text-ink">{{ l.name }}</p>
                        <button
                            type="button"
                            class="shrink-0 cursor-pointer text-muted hover:text-debt lg:hidden"
                            :aria-label="t('checkout.remove')"
                            @click="lines = lines.filter((x) => x !== l)"
                        >
                            <el-icon :size="18"><Delete /></el-icon>
                        </button>
                    </div>
                    <label class="block">
                        <span class="mb-1 block text-xs text-muted">{{ t('fields.quantity') }}, {{ t(`units.${l.unit}`) }}</span>
                        <el-input-number
                            v-model="l.quantity"
                            :min="l.unit === 'dona' ? 1 : 0.001"
                            :precision="l.unit === 'dona' ? 0 : 3"
                            controls-position="right"
                            class="w-full!"
                        />
                    </label>
                    <label
                        v-if="auth.isOwner"
                        class="block"
                    >
                        <span class="mb-1 block text-xs text-muted">{{ t('receipts.costPrice') }}</span>
                        <MoneyInput v-model="l.cost_price" />
                    </label>
                    <label
                        v-if="auth.isOwner"
                        class="block"
                    >
                        <span class="mb-1 block text-xs text-muted">{{ t('receipts.sellPrice') }}</span>
                        <MoneyInput v-model="l.sell_price" />
                    </label>
                    <label class="block">
                        <span class="mb-1 block text-xs text-muted">{{ t('receipts.expiry') }}</span>
                        <el-date-picker
                            v-model="l.expiry_date"
                            type="date"
                            value-format="YYYY-MM-DD"
                            format="DD.MM.YYYY"
                            class="w-full!"
                        />
                    </label>
                    <button
                        type="button"
                        class="hidden size-10 cursor-pointer items-center justify-center rounded-lg text-muted hover:bg-debt-soft hover:text-debt lg:flex"
                        :aria-label="t('checkout.remove')"
                        @click="lines = lines.filter((x) => x !== l)"
                    >
                        <el-icon :size="18"><Delete /></el-icon>
                    </button>
                </li>
            </ul>
            <div class="flex flex-col gap-3 border-t border-line p-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
                <p
                    v-if="auth.isOwner"
                    class="text-base"
                >
                    <span class="text-muted">{{ t('receipts.total') }}:</span>
                    <span class="num ml-2 text-xl font-semibold text-ink">{{ money(total) }}</span>
                </p>
                <el-button
                    type="primary"
                    class="h-12! px-8! text-base! sm:ml-auto"
                    :loading="saving"
                    :disabled="lines.length === 0"
                    @click="save"
                >
                    {{ t('receipts.save') }}
                </el-button>
            </div>
        </AppCard>

        <ProductFormDialog
            v-model="createOpen"
            :initial-barcode="createBarcode"
            :initial-name="createName"
            @saved="add"
        />
    </div>
</template>
