<!-- ProductsView.vue — the catalogue with stock levels; the owner edits prices and stock here -->
<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ArrowDown, Plus, Search } from '@element-plus/icons-vue'
import { categoriesApi, productsApi } from '../api'
import type { Category, Product } from '../api/types'
import AppCard from '../components/AppCard.vue'
import CameraScanner from '../components/CameraScanner.vue'
import ProductFormDialog from '../components/ProductFormDialog.vue'
import CategoriesDialog from '../features/products/components/CategoriesDialog.vue'
import ImportDialog from '../features/products/components/ImportDialog.vue'
import { useAuthStore } from '../stores/auth'
import { useShopStore } from '../stores/shop'
import { daysUntil, formatDate } from '../utils/format'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const PAGE_SIZE = 50
type Status = '' | 'low' | 'expiring' | 'archived'

const { t } = useI18n()
const { money, qty } = useFormat()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const shop = useShopStore()

const initialStatus = (['low', 'expiring', 'archived'] as const).find((s) => s === route.query.status) ?? ''
const filters = reactive({ q: '', category_id: '' as number | '', status: initialStatus as Status })
const rows = ref<Product[]>([])
const categories = ref<Category[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)

const formOpen = ref(false)
const editing = ref<Product | null>(null)
const categoriesOpen = ref(false)
const importOpen = ref(false)
const cameraOpen = ref(false)

function onCameraCode(code: string): void {
    cameraOpen.value = false
    filters.q = code
}
let timer: ReturnType<typeof setTimeout> | undefined

async function load(reset = true): Promise<void> {
    if (reset) page.value = 1
    loading.value = true
    try {
        const res = await productsApi.list({
            q: filters.q.trim(),
            category_id: filters.category_id,
            status: filters.status,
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

async function loadCategories(): Promise<void> {
    categories.value = await categoriesApi.list().catch(() => [])
}

onMounted(() => {
    load()
    loadCategories()
})

watch(
    () => filters.q,
    () => {
        clearTimeout(timer)
        timer = setTimeout(() => load(), 250)
    }
)

function setStatus(status: Status): void {
    router.replace({ query: status ? { status } : {} })
    load()
}

function open(p: Product | null): void {
    if (!auth.isOwner) return
    editing.value = p
    formOpen.value = true
}

function saved(): void {
    load()
    shop.refreshAlerts()
}

async function exportCsv(): Promise<void> {
    try {
        const res = await productsApi.exportCsv()
        const blob = await res.blob()
        const name = /filename="([^"]+)"/.exec(res.headers.get('Content-Disposition') ?? '')?.[1] ?? 'products.csv'
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = name
        a.click()
        URL.revokeObjectURL(url)
    } catch (err) {
        showError(err)
    }
}

function onMenu(command: string | number | object): void {
    if (command === 'bulk') router.push('/products/bulk')
    else if (command === 'export') exportCsv()
    else if (command === 'import') importOpen.value = true
    else if (command === 'categories') categoriesOpen.value = true
}

// Full class names so Tailwind sees them.
const cols = computed(() =>
    auth.isOwner ? 'md:grid-cols-[minmax(0,1fr)_120px_130px_130px]' : 'md:grid-cols-[minmax(0,1fr)_120px_130px]'
)

function stockClass(p: Product): string {
    if (p.stock <= 0) return 'text-debt'
    if (p.stock <= p.low_stock) return 'text-warn'
    return 'text-ink'
}

function expiry(p: Product): { text: string; cls: string } | null {
    if (!p.expiry_date) return null
    const days = daysUntil(p.expiry_date)
    if (days < 0) return { text: t('products.expired'), cls: 'bg-debt-soft text-debt' }
    if (days === 0) return { text: t('products.expiresToday'), cls: 'bg-debt-soft text-debt' }
    if (days <= 7) return { text: t('products.expiresIn', { days }), cls: 'bg-warn-soft text-warn' }
    return { text: formatDate(p.expiry_date, false), cls: 'bg-surface text-muted' }
}
</script>

<template>
    <AppCard :padded="false">
        <template #actions>
            <div class="flex w-full flex-col gap-3">
                <div class="flex flex-col gap-3 md:flex-row md:items-center">
                    <el-input
                        v-model="filters.q"
                        :placeholder="t('products.search')"
                        :prefix-icon="Search"
                        clearable
                        class="md:max-w-96"
                    >
                        <template #append>
                            <el-button @click="cameraOpen = true">{{ t('scanner.button') }}</el-button>
                        </template>
                    </el-input>
                    <el-select
                        v-model="filters.category_id"
                        clearable
                        :placeholder="t('products.allCategories')"
                        class="md:max-w-60"
                        @change="load()"
                    >
                        <el-option
                            v-for="c in categories"
                            :key="c.id"
                            :value="c.id"
                            :label="c.name"
                        />
                    </el-select>
                    <div
                        v-if="auth.isOwner"
                        class="flex gap-2 md:ml-auto"
                    >
                        <el-button
                            type="primary"
                            :icon="Plus"
                            class="flex-1 md:flex-none"
                            @click="open(null)"
                        >
                            {{ t('products.new') }}
                        </el-button>
                        <el-dropdown
                            trigger="click"
                            @command="onMenu"
                        >
                            <el-button>
                                {{ t('nav.more') }}
                                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                            </el-button>
                            <template #dropdown>
                                <el-dropdown-menu>
                                    <el-dropdown-item command="bulk">{{ t('products.bulk') }}</el-dropdown-item>
                                    <el-dropdown-item command="import">{{ t('products.import') }}</el-dropdown-item>
                                    <el-dropdown-item command="export">{{ t('products.export') }}</el-dropdown-item>
                                    <el-dropdown-item
                                        command="categories"
                                        divided
                                    >
                                        {{ t('products.categories') }}
                                    </el-dropdown-item>
                                </el-dropdown-menu>
                            </template>
                        </el-dropdown>
                    </div>
                </div>
                <div class="flex items-center gap-3 overflow-x-auto">
                    <el-radio-group
                        v-model="filters.status"
                        @change="setStatus(filters.status)"
                    >
                        <el-radio-button value="">{{ t('products.status.all') }}</el-radio-button>
                        <el-radio-button value="low">
                            {{ t('products.status.low') }}
                            <span
                                v-if="shop.alerts.low_stock"
                                class="ml-1 text-warn"
                            >{{ shop.alerts.low_stock }}</span>
                        </el-radio-button>
                        <el-radio-button value="expiring">
                            {{ t('products.status.expiring') }}
                            <span
                                v-if="shop.alerts.expiring"
                                class="ml-1 text-warn"
                            >{{ shop.alerts.expiring }}</span>
                        </el-radio-button>
                        <el-radio-button
                            v-if="auth.isOwner"
                            value="archived"
                        >
                            {{ t('products.status.archived') }}
                        </el-radio-button>
                    </el-radio-group>
                    <span class="ml-auto shrink-0 text-sm text-muted">{{ t('products.found', { n: total }) }}</span>
                </div>
            </div>
        </template>

        <div v-loading="loading && rows.length === 0">
            <el-empty
                v-if="!loading && rows.length === 0"
                :description="t('products.empty')"
            >
                <p
                    v-if="auth.isOwner && !filters.q && !filters.status"
                    class="text-sm text-muted"
                >
                    {{ t('products.emptyHint') }}
                </p>
            </el-empty>

            <div
                v-if="rows.length"
                class="hidden gap-4 border-b border-line px-5 py-2.5 text-xs font-medium text-muted md:grid"
                :class="cols"
            >
                <span>{{ t('products.name') }}</span>
                <span class="text-right">{{ t('products.stock') }}</span>
                <span class="text-right">{{ t('products.sellPrice') }}</span>
                <span
                    v-if="auth.isOwner"
                    class="text-right"
                >{{ t('products.costPrice') }}</span>
            </div>
            <ul class="divide-y divide-line">
                <li
                    v-for="p in rows"
                    :key="p.id"
                    class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-1 px-4 py-3 sm:px-5"
                    :class="[cols, auth.isOwner ? 'cursor-pointer hover:bg-surface' : '', p.is_active ? '' : 'opacity-60']"
                    @click="open(p)"
                >
                    <div class="min-w-0">
                        <p class="truncate font-medium text-ink">{{ p.name }}</p>
                        <p class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted">
                            <span>{{ p.category_name ?? t('products.noCategory') }}</span>
                            <span v-if="p.barcode">· {{ p.barcode }}</span>
                            <span
                                v-if="expiry(p)"
                                class="rounded px-1.5 py-0.5 font-medium"
                                :class="expiry(p)?.cls"
                            >{{ expiry(p)?.text }}</span>
                        </p>
                    </div>
                    <span
                        class="num text-right font-semibold md:order-none"
                        :class="stockClass(p)"
                    >{{ qty(p.stock, p.unit) }}</span>
                    <span class="num col-span-2 text-sm text-ink md:col-span-1 md:text-right md:text-base">
                        <span class="text-muted md:hidden">{{ t('products.sellPrice') }}: </span>{{ money(p.sell_price) }}
                        <template v-if="auth.isOwner && p.cost_price !== undefined">
                            <span class="text-muted md:hidden"> · {{ t('products.costPrice') }}: {{ money(p.cost_price) }}</span>
                        </template>
                    </span>
                    <span
                        v-if="auth.isOwner && p.cost_price !== undefined"
                        class="num hidden text-right text-muted md:block"
                    >{{ money(p.cost_price) }}</span>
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

    <ProductFormDialog
        v-model="formOpen"
        :product="editing"
        @saved="saved"
    />
    <CameraScanner
        v-model="cameraOpen"
        @detect="onCameraCode"
    />
    <CategoriesDialog
        v-model="categoriesOpen"
        @changed="loadCategories(), load()"
    />
    <ImportDialog
        v-model="importOpen"
        @imported="load(), loadCategories(), shop.refreshAlerts()"
    />
</template>
