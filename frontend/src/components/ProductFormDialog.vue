<!-- ProductFormDialog.vue — create/edit a product (owner); stocktake and movement history on edit -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { categoriesApi, productsApi } from '../api'
import type { Category, Product, ProductInput, StockMovement, Unit } from '../api/types'
import MoneyInput from './MoneyInput.vue'
import CameraScanner from './CameraScanner.vue'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const props = defineProps<{ modelValue: boolean; product?: Product | null; initialBarcode?: string; initialName?: string }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; saved: [product: Product] }>()

const { t } = useI18n()
const { qty, date } = useFormat()

const tab = ref('main')
const saving = ref(false)
const categories = ref<Category[]>([])
const movements = ref<StockMovement[]>([])
const nameError = ref('')
const priceError = ref('')

const form = reactive({
    name: '',
    category: null as number | string | null,
    unit: 'dona' as Unit,
    barcode: '',
    cost_price: null as number | null,
    sell_price: null as number | null,
    stock: 0,
    low_stock: 0,
    expiry_date: null as string | null,
})

const adjust = reactive({ stock: 0, note: '' })
const cameraOpen = ref(false)

function onCameraCode(code: string): void {
    form.barcode = code
    cameraOpen.value = false
}

const isEdit = computed(() => Boolean(props.product))
const precision = computed(() => (form.unit === 'dona' ? 0 : 3))
const margin = computed(() => {
    if (!form.cost_price || !form.sell_price) return null
    return Math.round(((form.sell_price - form.cost_price) / form.cost_price) * 100)
})

watch(
    () => props.modelValue,
    async (open) => {
        if (!open) return
        tab.value = 'main'
        nameError.value = priceError.value = ''
        const p = props.product
        form.name = p?.name ?? props.initialName ?? ''
        form.category = p?.category_id ?? null
        form.unit = p?.unit ?? 'dona'
        form.barcode = p?.barcode ?? props.initialBarcode ?? ''
        form.cost_price = p?.cost_price ?? null
        form.sell_price = p?.sell_price ?? null
        form.stock = 0
        form.low_stock = p?.low_stock ?? 0
        form.expiry_date = p?.expiry_date ?? null
        adjust.stock = p?.stock ?? 0
        adjust.note = ''
        movements.value = []
        categories.value = await categoriesApi.list().catch(() => [])
    }
)

watch(tab, async (value) => {
    if (value === 'history' && props.product) {
        movements.value = await productsApi.movements(props.product.id).catch(() => [])
    }
})

function input(): ProductInput {
    const category = form.category
    return {
        name: form.name.trim(),
        category_id: typeof category === 'number' ? category : null,
        category_name: typeof category === 'string' && category.trim() ? category.trim() : null,
        unit: form.unit,
        barcode: form.barcode.trim() || null,
        cost_price: form.cost_price ?? 0,
        sell_price: form.sell_price ?? 0,
        low_stock: form.low_stock ?? 0,
        expiry_date: form.expiry_date || null,
        ...(isEdit.value ? {} : { stock: form.stock ?? 0 }),
    }
}

async function save(): Promise<void> {
    nameError.value = form.name.trim() ? '' : t('products.nameRequired')
    priceError.value = form.sell_price ? '' : t('products.priceRequired')
    if (nameError.value || priceError.value) return
    saving.value = true
    try {
        const saved = props.product
            ? await productsApi.update(props.product.id, input())
            : await productsApi.create(input())
        ElMessage.success(isEdit.value ? t('common.saved') : t('products.created'))
        emit('saved', saved)
        emit('update:modelValue', false)
    } catch (err) {
        showError(err)
    } finally {
        saving.value = false
    }
}

async function saveAdjust(): Promise<void> {
    if (!props.product) return
    saving.value = true
    try {
        const saved = await productsApi.adjust(props.product.id, adjust.stock ?? 0, adjust.note.trim())
        ElMessage.success(t('products.adjusted'))
        emit('saved', saved)
        emit('update:modelValue', false)
    } catch (err) {
        showError(err)
    } finally {
        saving.value = false
    }
}

async function toggleActive(): Promise<void> {
    const p = props.product
    if (!p) return
    if (p.is_active) {
        try {
            await ElMessageBox.confirm(t('products.archiveConfirm', { name: p.name }), t('common.confirm'), {
                type: 'warning',
                confirmButtonText: t('products.archive'),
                cancelButtonText: t('common.cancel'),
            })
        } catch {
            return
        }
    }
    saving.value = true
    try {
        const saved = await productsApi.setActive(p.id, !p.is_active)
        emit('saved', saved)
        emit('update:modelValue', false)
    } catch (err) {
        showError(err)
    } finally {
        saving.value = false
    }
}
</script>

<template>
    <el-dialog
        :model-value="modelValue"
        :title="product ? product.name : t('products.new')"
        width="min(620px, 96vw)"
        align-center
        append-to-body
        @update:model-value="emit('update:modelValue', $event)"
    >
        <el-tabs
            v-if="isEdit"
            v-model="tab"
            class="-mt-4"
        >
            <el-tab-pane
                :label="t('products.main')"
                name="main"
            />
            <el-tab-pane
                :label="t('products.adjust')"
                name="adjust"
            />
            <el-tab-pane
                :label="t('products.history')"
                name="history"
            />
        </el-tabs>

        <el-form
            v-show="tab === 'main'"
            label-position="top"
            @submit.prevent="save"
        >
            <el-form-item
                :label="t('products.name')"
                :error="nameError"
                required
            >
                <el-input
                    v-model="form.name"
                    :placeholder="t('products.namePlaceholder')"
                    maxlength="200"
                />
            </el-form-item>
            <div class="grid gap-x-4 sm:grid-cols-2">
                <el-form-item :label="t('products.category')">
                    <el-select
                        v-model="form.category"
                        filterable
                        allow-create
                        clearable
                        default-first-option
                        :placeholder="t('products.categoryPlaceholder')"
                    >
                        <el-option
                            v-for="c in categories"
                            :key="c.id"
                            :value="c.id"
                            :label="c.name"
                        />
                    </el-select>
                </el-form-item>
                <el-form-item :label="t('products.unit')">
                    <el-radio-group
                        v-model="form.unit"
                        class="w-full"
                    >
                        <el-radio-button
                            v-for="u in (['dona', 'kg', 'litr'] as const)"
                            :key="u"
                            :value="u"
                        >
                            {{ t(`units.${u}`) }}
                        </el-radio-button>
                    </el-radio-group>
                </el-form-item>
            </div>
            <el-form-item :label="`${t('products.barcode')} (${t('common.optional')})`">
                <el-input
                    v-model="form.barcode"
                    :placeholder="t('products.barcodePlaceholder')"
                    maxlength="64"
                    @keydown.enter.prevent
                >
                    <template #append>
                        <el-button @click="cameraOpen = true">{{ t('scanner.button') }}</el-button>
                    </template>
                </el-input>
            </el-form-item>
            <div class="grid gap-x-4 sm:grid-cols-2">
                <el-form-item :label="t('products.costPrice')">
                    <MoneyInput v-model="form.cost_price" />
                </el-form-item>
                <el-form-item
                    :label="t('products.sellPrice')"
                    :error="priceError"
                    required
                >
                    <MoneyInput v-model="form.sell_price" />
                    <p
                        v-if="margin !== null"
                        class="mt-1 text-xs"
                        :class="margin < 0 ? 'text-debt' : 'text-muted'"
                    >
                        {{ t('products.margin', { percent: margin }) }}
                    </p>
                </el-form-item>
            </div>
            <div class="grid gap-x-4 sm:grid-cols-3">
                <el-form-item
                    v-if="!isEdit"
                    :label="t('products.initialStock')"
                >
                    <el-input-number
                        v-model="form.stock"
                        :precision="precision"
                        :step="1"
                        :min="0"
                        controls-position="right"
                        class="w-full!"
                    />
                </el-form-item>
                <el-form-item :label="t('products.lowStock')">
                    <el-input-number
                        v-model="form.low_stock"
                        :precision="precision"
                        :min="0"
                        controls-position="right"
                        class="w-full!"
                    />
                </el-form-item>
                <el-form-item :label="t('products.expiry')">
                    <el-date-picker
                        v-model="form.expiry_date"
                        type="date"
                        value-format="YYYY-MM-DD"
                        format="DD.MM.YYYY"
                        class="w-full!"
                    />
                </el-form-item>
            </div>
            <p class="-mt-2 text-xs text-muted">{{ t('products.lowStockHint') }}</p>
        </el-form>

        <div v-if="tab === 'adjust' && product">
            <p class="mb-4 text-sm text-muted">{{ t('products.adjustText') }}</p>
            <p class="mb-4 text-sm">
                {{ t('products.stock') }}: <span class="num font-semibold text-ink">{{ qty(product.stock, product.unit) }}</span>
            </p>
            <label class="mb-2 block text-sm font-medium text-ink">{{ t('products.countedStock') }}</label>
            <el-input-number
                v-model="adjust.stock"
                :precision="product.unit === 'dona' ? 0 : 3"
                controls-position="right"
                class="w-full!"
            />
            <el-input
                v-model="adjust.note"
                class="mt-3"
                :placeholder="t('products.adjustNotePlaceholder')"
                maxlength="200"
            />
        </div>

        <div
            v-if="tab === 'history'"
            class="max-h-[50vh] overflow-y-auto"
        >
            <el-empty
                v-if="movements.length === 0"
                :description="t('products.historyEmpty')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="m in movements"
                    :key="m.id"
                    class="flex items-center gap-3 py-2.5 text-sm"
                >
                    <span class="min-w-0 flex-1">
                        <span class="block text-ink">
                            {{ t(`products.movement.${m.type}`) }}<template v-if="m.sale_id"> #{{ m.sale_id }}</template>
                        </span>
                        <span class="block text-xs text-muted">{{ date(m.created_at) }} · {{ m.user_name }}<template v-if="m.note"> · {{ m.note }}</template></span>
                    </span>
                    <span
                        class="num shrink-0 font-medium"
                        :class="m.quantity > 0 ? 'text-paid' : 'text-debt'"
                    >{{ m.quantity > 0 ? '+' : '' }}{{ qty(m.quantity, product?.unit ?? 'dona') }}</span>
                    <span class="num w-20 shrink-0 text-right text-xs text-muted">→ {{ qty(m.stock_after, product?.unit ?? 'dona') }}</span>
                </li>
            </ul>
        </div>

        <template #footer>
            <div class="flex items-center gap-2">
                <el-button
                    v-if="product && tab === 'main'"
                    :type="product.is_active ? 'danger' : 'success'"
                    plain
                    :disabled="saving"
                    @click="toggleActive"
                >
                    {{ product.is_active ? t('products.archive') : t('products.restore') }}
                </el-button>
                <span class="flex-1" />
                <el-button @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
                <el-button
                    v-if="tab === 'main'"
                    type="primary"
                    :loading="saving"
                    @click="save"
                >
                    {{ t('common.save') }}
                </el-button>
                <el-button
                    v-else-if="tab === 'adjust'"
                    type="primary"
                    :loading="saving"
                    @click="saveAdjust"
                >
                    {{ t('products.adjust') }}
                </el-button>
            </div>
        </template>
    </el-dialog>
    <CameraScanner
        v-model="cameraOpen"
        @detect="onCameraCode"
    />
</template>
