<!-- ReceiptsView.vue — incoming goods history -->
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus } from '@element-plus/icons-vue'
import { receiptsApi } from '../api'
import type { Receipt } from '../api/types'
import AppCard from '../components/AppCard.vue'
import { useAuthStore } from '../stores/auth'
import { showError } from '../utils/errors'
import { useFormat } from '../utils/useFormat'

const PAGE_SIZE = 30

const { t } = useI18n()
const { money, qty, date } = useFormat()
const auth = useAuthStore()

const rows = ref<Receipt[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const detail = ref<Receipt | null>(null)
const detailOpen = ref(false)

async function load(reset = true): Promise<void> {
    if (reset) page.value = 1
    loading.value = true
    try {
        const res = await receiptsApi.list({ page: page.value, limit: PAGE_SIZE })
        rows.value = reset ? res.items : [...rows.value, ...res.items]
        total.value = res.total
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

onMounted(load)

async function open(r: Receipt): Promise<void> {
    detailOpen.value = true
    detail.value = null
    try {
        detail.value = await receiptsApi.get(r.id)
    } catch (err) {
        showError(err)
        detailOpen.value = false
    }
}
</script>

<template>
    <AppCard :padded="false">
        <template #actions>
            <span class="text-sm text-muted">{{ t('products.found', { n: total }) }}</span>
            <RouterLink to="/receipts/new">
                <el-button
                    type="primary"
                    :icon="Plus"
                >
                    {{ t('receipts.new') }}
                </el-button>
            </RouterLink>
        </template>

        <div v-loading="loading && rows.length === 0">
            <el-empty
                v-if="!loading && rows.length === 0"
                :description="t('receipts.empty')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="r in rows"
                    :key="r.id"
                >
                    <button
                        type="button"
                        class="flex w-full cursor-pointer items-center gap-3 px-4 py-3.5 text-left hover:bg-surface sm:px-5"
                        @click="open(r)"
                    >
                        <span class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand-soft text-brand" aria-hidden="true">
                            <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                                <path d="M3 7h11v9H3zM14 10h4l3 3v3h-7M7 19a2 2 0 1 0 0-.01M17 19a2 2 0 1 0 0-.01" />
                            </svg>
                        </span>
                        <span class="min-w-0 flex-1">
                            <span class="block truncate font-medium text-ink">{{ r.supplier || `#${r.id}` }}</span>
                            <span class="block truncate text-xs text-muted">
                                {{ t('receipts.itemsCount', { n: r.items_count }) }} · {{ t('receipts.by', { name: r.user_name, time: date(r.created_at) }) }}
                            </span>
                        </span>
                        <span
                            v-if="auth.isOwner && r.total_cost !== undefined"
                            class="num shrink-0 font-semibold text-ink"
                        >{{ money(r.total_cost) }}</span>
                    </button>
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

    <el-drawer
        v-model="detailOpen"
        :title="detail ? detail.supplier || `#${detail.id}` : ''"
        size="min(480px, 100vw)"
    >
        <div
            v-loading="!detail"
            class="min-h-40"
        >
            <template v-if="detail">
                <p class="text-sm text-muted">{{ t('receipts.by', { name: detail.user_name, time: date(detail.created_at) }) }}</p>
                <p
                    v-if="detail.note"
                    class="mt-2 text-sm text-ink"
                >
                    {{ detail.note }}
                </p>
                <ul class="mt-4 divide-y divide-line rounded-xl border border-line">
                    <li
                        v-for="item in detail.items"
                        :key="item.product_id"
                        class="flex items-start justify-between gap-3 px-4 py-3"
                    >
                        <span class="min-w-0">
                            <span class="block font-medium text-ink">{{ item.product_name }}</span>
                            <span class="num block text-xs text-muted">
                                {{ qty(item.quantity, item.unit) }}<template v-if="item.cost_price !== undefined"> × {{ money(item.cost_price) }}</template>
                            </span>
                        </span>
                        <span
                            v-if="item.total !== undefined"
                            class="num shrink-0 font-medium text-ink"
                        >{{ money(item.total) }}</span>
                    </li>
                </ul>
                <div
                    v-if="detail.total_cost !== undefined"
                    class="mt-4 flex justify-between text-base"
                >
                    <span class="font-medium text-ink">{{ t('receipts.total') }}</span>
                    <span class="num font-semibold text-ink">{{ money(detail.total_cost) }}</span>
                </div>
            </template>
        </div>
    </el-drawer>
</template>
