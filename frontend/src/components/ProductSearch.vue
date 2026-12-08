<!-- ProductSearch.vue — search by name or scan a barcode (USB scanners type the code and press Enter) -->
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search } from '@element-plus/icons-vue'
import { productsApi } from '../api'
import type { Product } from '../api/types'
import { useFormat } from '../utils/useFormat'
import { showError } from '../utils/errors'
import { beep } from '../utils/barcode'
import CameraScanner from './CameraScanner.vue'

const props = withDefaults(
    defineProps<{
        placeholder?: string
        autofocus?: boolean
        /** Grab printable keys typed anywhere on the page (scanner without focus). */
        captureTyping?: boolean
        size?: 'default' | 'large'
        /** Close the camera after a weighed (kg/litr) product: its quantity dialog comes next. */
        closeCameraOnWeighed?: boolean
    }>(),
    { size: 'large' }
)

const emit = defineEmits<{ select: [product: Product]; notFound: [query: string] }>()

const { t } = useI18n()
const { money, qty } = useFormat()

const query = ref('')
const results = ref<Product[]>([])
const open = ref(false)
const highlighted = ref(0)
const notFoundQuery = ref('')
const inputRef = ref<HTMLInputElement>()
let timer: ReturnType<typeof setTimeout> | undefined
let seq = 0

const cameraOpen = ref(false)
const cameraStatus = ref<{ text: string; ok: boolean } | null>(null)
let statusTimer: ReturnType<typeof setTimeout> | undefined

function showStatus(text: string, ok: boolean): void {
    cameraStatus.value = { text, ok }
    clearTimeout(statusTimer)
    statusTimer = setTimeout(() => (cameraStatus.value = null), 2500)
}

function openCamera(): void {
    cameraStatus.value = null
    cameraOpen.value = true
}

/** A code read by the camera: same lookup as a scanner, but the camera stays open for the next item. */
async function onCameraCode(code: string): Promise<void> {
    try {
        const list = await productsApi.search(code)
        const product = list.find((p) => p.barcode === code)
        if (!product) {
            beep(false)
            showStatus(t('checkout.notFound', { q: code }), false)
            emit('notFound', code)
            return
        }
        if (props.closeCameraOnWeighed && product.unit !== 'dona') cameraOpen.value = false
        emit('select', product)
        showStatus(t('scanner.added', { name: product.name }), true)
    } catch (err) {
        showError(err)
    }
}

const showList = computed(() => open.value && query.value.trim() !== '' && (results.value.length > 0 || notFoundQuery.value !== ''))

async function search(q: string): Promise<Product[]> {
    const mine = ++seq
    const list = await productsApi.search(q)
    if (mine === seq) {
        results.value = list
        highlighted.value = 0
        notFoundQuery.value = list.length === 0 ? q : ''
    }
    return list
}

watch(query, (value) => {
    clearTimeout(timer)
    const q = value.trim()
    if (!q) {
        results.value = []
        notFoundQuery.value = ''
        return
    }
    open.value = true
    // Scanners type digits fast; only search names while a person types.
    timer = setTimeout(() => search(q).catch(() => undefined), 180)
})

function pick(product: Product): void {
    emit('select', product)
    query.value = ''
    results.value = []
    open.value = false
    notFoundQuery.value = ''
    inputRef.value?.focus()
}

async function submit(): Promise<void> {
    clearTimeout(timer)
    const q = query.value.trim()
    if (!q) return
    try {
        const list = await search(q)
        const exact = list.find((p) => p.barcode === q)
        if (exact) return pick(exact)
        if (list.length === 1) return pick(list[0])
        if (list.length === 0) {
            emit('notFound', q)
            open.value = true
            return
        }
        const current = list[highlighted.value]
        if (open.value && current) return pick(current)
        open.value = true
    } catch (err) {
        showError(err)
    }
}

function onKeydown(e: KeyboardEvent): void {
    if (e.key === 'ArrowDown') {
        e.preventDefault()
        open.value = true
        highlighted.value = Math.min(highlighted.value + 1, results.value.length - 1)
    } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        highlighted.value = Math.max(highlighted.value - 1, 0)
    } else if (e.key === 'Escape') {
        query.value = ''
        open.value = false
    }
}

function isEditable(el: EventTarget | null): boolean {
    if (!(el instanceof HTMLElement)) return false
    return el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName)
}

function onWindowKey(e: KeyboardEvent): void {
    if (!props.captureTyping || e.ctrlKey || e.metaKey || e.altKey || e.key.length !== 1) return
    if (cameraOpen.value || isEditable(e.target) || document.querySelector('.el-overlay:not([style*="display: none"])')) return
    e.preventDefault()
    inputRef.value?.focus()
    query.value += e.key
}

watch(
    () => props.captureTyping,
    (on) => {
        window.removeEventListener('keydown', onWindowKey)
        if (on) window.addEventListener('keydown', onWindowKey)
    },
    { immediate: true }
)
onBeforeUnmount(() => {
    window.removeEventListener('keydown', onWindowKey)
    clearTimeout(timer)
    clearTimeout(statusTimer)
})

function onBlur(): void {
    // Let a click on a result land first.
    setTimeout(() => (open.value = false), 150)
}

defineExpose({
    focus: () => inputRef.value?.focus(),
    closeCamera: () => (cameraOpen.value = false),
})
</script>

<template>
    <div class="relative">
        <label class="sr-only" for="product-search">{{ placeholder ?? t('checkout.searchPlaceholder') }}</label>
        <div
            class="flex items-center gap-2 rounded-xl border-2 border-line bg-white px-3 transition-colors focus-within:border-brand"
            :class="size === 'large' ? 'h-14' : 'h-11'"
        >
            <el-icon
                :size="size === 'large' ? 22 : 18"
                class="text-muted"
            ><Search /></el-icon>
            <input
                id="product-search"
                ref="inputRef"
                v-model="query"
                type="search"
                autocomplete="off"
                enterkeyhint="search"
                :autofocus="autofocus"
                :placeholder="placeholder ?? t('checkout.searchPlaceholder')"
                class="h-full min-w-0 flex-1 bg-transparent text-ink outline-none placeholder:text-muted"
                :class="size === 'large' ? 'text-lg' : 'text-base'"
                @keydown.enter.prevent="submit"
                @keydown="onKeydown"
                @focus="open = true"
                @blur="onBlur"
            >
            <button
                type="button"
                class="-mr-1 flex shrink-0 cursor-pointer items-center gap-1.5 rounded-lg bg-brand-soft px-3 text-brand hover:bg-brand hover:text-white"
                :class="size === 'large' ? 'h-11' : 'h-9'"
                :aria-label="t('scanner.open')"
                @click="openCamera"
            >
                <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M7 8v8M10 8v8M13 8v8M17 8v8" />
                </svg>
                <span class="hidden text-sm font-medium sm:inline">{{ t('scanner.button') }}</span>
            </button>
        </div>

        <div
            v-if="showList"
            class="absolute inset-x-0 top-full z-40 mt-2 max-h-[60vh] overflow-y-auto rounded-xl border border-line bg-white py-1 shadow-lg"
        >
            <p
                v-if="results.length === 0"
                class="px-4 py-4 text-sm text-muted"
            >
                {{ t('checkout.notFound', { q: notFoundQuery }) }}
            </p>
            <button
                v-for="(p, i) in results"
                :key="p.id"
                type="button"
                class="flex w-full cursor-pointer items-center gap-3 px-4 py-3 text-left"
                :class="i === highlighted ? 'bg-brand-soft' : 'hover:bg-surface'"
                @mousedown.prevent
                @click="pick(p)"
                @mouseenter="highlighted = i"
            >
                <span class="min-w-0 flex-1">
                    <span class="block truncate font-medium text-ink">{{ p.name }}</span>
                    <span class="block truncate text-xs text-muted">
                        <template v-if="p.barcode">{{ p.barcode }} · </template>
                        <span :class="p.stock <= 0 ? 'text-debt' : ''">{{ t('checkout.stockLeft', { stock: qty(p.stock, p.unit) }) }}</span>
                    </span>
                </span>
                <span class="num shrink-0 font-semibold text-ink">{{ money(p.sell_price) }}</span>
            </button>
        </div>

        <CameraScanner
            v-model="cameraOpen"
            continuous
            :status="cameraStatus"
            @detect="onCameraCode"
        />
    </div>
</template>
