<!-- ProductsBulkView.vue — spreadsheet-like entry for many products at once (owner) -->
<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { onBeforeRouteLeave } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { categoriesApi, productsApi } from '../api'
import type { BulkResult, BulkRow, Category, Product, Unit } from '../api/types'
import AppCard from '../components/AppCard.vue'
import { bulkErrorText } from '../features/products/bulkErrors'
import { useShopStore } from '../stores/shop'
import { showError } from '../utils/errors'

interface Row {
    id?: number
    name: string
    category: string
    unit: Unit
    barcode: string
    cost: string
    sell: string
    stock: string
    low: string
    expiry: string
    error?: string
    /** Snapshot for edit mode, to send only changed rows. */
    original?: string
}

const COLUMNS = ['name', 'category', 'unit', 'barcode', 'cost', 'sell', 'stock', 'low', 'expiry'] as const

const { t } = useI18n()
const shop = useShopStore()

const mode = ref<'new' | 'edit'>('new')
const rows = ref<Row[]>([])
const categories = ref<Category[]>([])
const saving = ref(false)
const loading = ref(false)
const editCategory = ref<number | ''>('')

function emptyRow(): Row {
    return { name: '', category: '', unit: 'dona', barcode: '', cost: '', sell: '', stock: '', low: '', expiry: '' }
}

function addRows(n = 10): void {
    for (let i = 0; i < n; i++) rows.value.push(emptyRow())
}

function snapshot(r: Row): string {
    return JSON.stringify(COLUMNS.map((c) => r[c]))
}

function fromProduct(p: Product): Row {
    const r: Row = {
        id: p.id,
        name: p.name,
        category: p.category_name ?? '',
        unit: p.unit,
        barcode: p.barcode ?? '',
        cost: String(p.cost_price ?? 0),
        sell: String(p.sell_price),
        stock: String(p.stock).replace('.', ','),
        low: String(p.low_stock).replace('.', ','),
        expiry: p.expiry_date ?? '',
    }
    r.original = snapshot(r)
    return r
}

onMounted(async () => {
    addRows(15)
    categories.value = await categoriesApi.list().catch(() => [])
})

async function switchMode(next: 'new' | 'edit'): Promise<void> {
    mode.value = next
    rows.value = []
    if (next === 'new') {
        addRows(15)
        return
    }
    await loadExisting()
}

async function loadExisting(): Promise<void> {
    loading.value = true
    try {
        const res = await productsApi.list({ category_id: editCategory.value, limit: 500 })
        rows.value = res.items.map(fromProduct)
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

const money = (s: string): number => Number(s.replace(/\D/g, '') || 0)
const decimal = (s: string): number => Number(s.replace(/\s/g, '').replace(',', '.') || 0)

function changed(r: Row): boolean {
    if (r.id) return r.original !== snapshot(r)
    return r.name.trim() !== ''
}

const pending = computed(() => rows.value.filter(changed))

function toBulk(r: Row): BulkRow {
    const out: BulkRow = {
        name: r.name.trim(),
        category_id: null,
        category_name: r.category.trim() || null,
        unit: r.unit,
        barcode: r.barcode.trim() || null,
        cost_price: money(r.cost),
        sell_price: money(r.sell),
        low_stock: decimal(r.low),
        expiry_date: r.expiry || null,
    }
    if (r.id) {
        out.id = r.id
        const before = r.original ? (JSON.parse(r.original) as string[])[COLUMNS.indexOf('stock')] : ''
        if (before !== r.stock) out.stock = decimal(r.stock)
    } else if (r.stock.trim()) {
        out.stock = decimal(r.stock)
    }
    return out
}

async function save(): Promise<void> {
    const list = pending.value
    if (list.length === 0) {
        ElMessage.info(t('products.bulkNothing'))
        return
    }
    for (const r of rows.value) r.error = undefined
    saving.value = true
    try {
        const res: BulkResult = await productsApi.bulk(list.map(toBulk))
        const failed = new Set<Row>()
        for (const e of res.errors) {
            const row = list[e.row]
            if (row) {
                row.error = bulkErrorText(e)
                failed.add(row)
            }
        }
        ElMessage.success(t('products.bulkSaved', { created: res.created, updated: res.updated }))
        shop.refreshAlerts()
        if (mode.value === 'new') {
            rows.value = rows.value.filter((r) => failed.has(r))
            addRows(Math.max(5, 15 - rows.value.length))
        } else {
            for (const r of list) if (!failed.has(r)) r.original = snapshot(r)
        }
        categories.value = await categoriesApi.list().catch(() => categories.value)
    } catch (err) {
        showError(err)
    } finally {
        saving.value = false
    }
}

// Enter moves down the same column, like a spreadsheet.
async function onEnter(r: number, c: number): Promise<void> {
    if (r === rows.value.length - 1) addRows(5)
    await nextTick()
    document.querySelector<HTMLElement>(`[data-cell="${r + 1}-${c}"]`)?.focus()
}

onBeforeRouteLeave(async () => {
    if (pending.value.length === 0) return true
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

const cell =
    'h-10 w-full min-w-0 rounded-md border border-transparent bg-transparent px-2 text-sm text-ink outline-none hover:border-line focus:border-brand focus:bg-white'
</script>

<template>
    <div class="space-y-4">
        <RouterLink
            to="/products"
            class="inline-flex items-center gap-1 text-sm text-muted hover:text-brand"
        >
            <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M15 18l-6-6 6-6" />
            </svg>
            {{ t('nav.products') }}
        </RouterLink>

        <AppCard :padded="false">
            <template #actions>
                <div class="flex w-full flex-col gap-3 md:flex-row md:items-center">
                    <el-radio-group
                        :model-value="mode"
                        @update:model-value="switchMode($event as 'new' | 'edit')"
                    >
                        <el-radio-button value="new">{{ t('products.bulkNew') }}</el-radio-button>
                        <el-radio-button value="edit">{{ t('products.bulkEdit') }}</el-radio-button>
                    </el-radio-group>
                    <el-select
                        v-if="mode === 'edit'"
                        v-model="editCategory"
                        clearable
                        :placeholder="t('products.allCategories')"
                        class="md:w-60!"
                        @change="loadExisting"
                    >
                        <el-option
                            v-for="c in categories"
                            :key="c.id"
                            :value="c.id"
                            :label="c.name"
                        />
                    </el-select>
                    <el-button
                        type="primary"
                        class="md:ml-auto"
                        :loading="saving"
                        :disabled="pending.length === 0"
                        @click="save"
                    >
                        {{ t('products.bulkSave', { n: pending.length }) }}
                    </el-button>
                </div>
            </template>

            <p class="border-b border-line px-5 py-3 text-sm text-muted">{{ t('products.bulkText') }}</p>

            <datalist id="bulk-categories">
                <option
                    v-for="c in categories"
                    :key="c.id"
                    :value="c.name"
                />
            </datalist>

            <div
                v-loading="loading"
                class="overflow-x-auto"
            >
                <table class="w-full min-w-[1100px] border-collapse text-left">
                    <thead>
                        <tr class="border-b border-line text-xs font-medium text-muted">
                            <th class="w-10 px-2 py-2 text-center">#</th>
                            <th class="px-2 py-2">{{ t('products.name') }} *</th>
                            <th class="w-40 px-2 py-2">{{ t('products.category') }}</th>
                            <th class="w-24 px-2 py-2">{{ t('products.unit') }}</th>
                            <th class="w-40 px-2 py-2">{{ t('products.barcode') }}</th>
                            <th class="w-28 px-2 py-2">{{ t('products.costPrice') }}</th>
                            <th class="w-28 px-2 py-2">{{ t('products.sellPrice') }} *</th>
                            <th class="w-24 px-2 py-2">{{ t('products.stock') }}</th>
                            <th class="w-24 px-2 py-2">{{ t('products.lowStock') }}</th>
                            <th class="w-36 px-2 py-2">{{ t('products.expiry') }}</th>
                        </tr>
                    </thead>
                    <tbody>
                        <template
                            v-for="(r, ri) in rows"
                            :key="ri"
                        >
                            <tr
                                class="border-b border-line"
                                :class="r.error ? 'bg-debt-soft' : changed(r) ? 'bg-brand-soft/40' : ''"
                            >
                                <td class="num px-2 text-center text-xs text-muted">{{ ri + 1 }}</td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.name"
                                        :data-cell="`${ri}-0`"
                                        :class="cell"
                                        maxlength="200"
                                        @keydown.enter.prevent="onEnter(ri, 0)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.category"
                                        :data-cell="`${ri}-1`"
                                        list="bulk-categories"
                                        :class="cell"
                                        maxlength="80"
                                        @keydown.enter.prevent="onEnter(ri, 1)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <select
                                        v-model="r.unit"
                                        :data-cell="`${ri}-2`"
                                        :class="cell"
                                        @keydown.enter.prevent="onEnter(ri, 2)"
                                    >
                                        <option
                                            v-for="u in (['dona', 'kg', 'litr'] as const)"
                                            :key="u"
                                            :value="u"
                                        >
                                            {{ t(`units.${u}`) }}
                                        </option>
                                    </select>
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.barcode"
                                        :data-cell="`${ri}-3`"
                                        :class="cell"
                                        maxlength="64"
                                        @keydown.enter.prevent="onEnter(ri, 3)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.cost"
                                        :data-cell="`${ri}-4`"
                                        inputmode="numeric"
                                        :class="[cell, 'num text-right']"
                                        @keydown.enter.prevent="onEnter(ri, 4)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.sell"
                                        :data-cell="`${ri}-5`"
                                        inputmode="numeric"
                                        :class="[cell, 'num text-right']"
                                        @keydown.enter.prevent="onEnter(ri, 5)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.stock"
                                        :data-cell="`${ri}-6`"
                                        inputmode="decimal"
                                        :class="[cell, 'num text-right']"
                                        @keydown.enter.prevent="onEnter(ri, 6)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.low"
                                        :data-cell="`${ri}-7`"
                                        inputmode="decimal"
                                        :class="[cell, 'num text-right']"
                                        @keydown.enter.prevent="onEnter(ri, 7)"
                                    >
                                </td>
                                <td class="px-1 py-0.5">
                                    <input
                                        v-model="r.expiry"
                                        :data-cell="`${ri}-8`"
                                        type="date"
                                        :class="cell"
                                        @keydown.enter.prevent="onEnter(ri, 8)"
                                    >
                                </td>
                            </tr>
                            <tr v-if="r.error">
                                <td />
                                <td
                                    colspan="9"
                                    class="px-3 pb-2 text-xs text-debt"
                                >
                                    {{ r.error }}
                                </td>
                            </tr>
                        </template>
                    </tbody>
                </table>
            </div>
            <div
                v-if="mode === 'new'"
                class="p-4"
            >
                <el-button @click="addRows(10)">{{ t('products.addRows') }}</el-button>
            </div>
        </AppCard>
    </div>
</template>
