<!-- ShiftGate.vue — shown at the counter until a shift is opened -->
<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import MoneyInput from '../../../components/MoneyInput.vue'
import { useShiftStore } from '../../../stores/shift'
import { showError } from '../../../utils/errors'

const { t } = useI18n()
const shiftStore = useShiftStore()

const openingCash = ref<number | null>(null)
const loading = ref(false)

async function open(): Promise<void> {
    loading.value = true
    try {
        await shiftStore.open(openingCash.value ?? 0)
        ElMessage.success(t('shift.opened'))
    } catch (err) {
        showError(err)
        await shiftStore.refresh().catch(() => undefined)
    } finally {
        loading.value = false
    }
}
</script>

<template>
    <div class="mx-auto mt-4 max-w-md rounded-2xl border border-line bg-white p-6 sm:mt-10 sm:p-8">
        <span class="flex size-12 items-center justify-center rounded-xl bg-brand-soft text-brand" aria-hidden="true">
            <svg class="size-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="6" width="18" height="13" rx="2" />
                <path d="M3 10h18M7 15h3" />
            </svg>
        </span>
        <h2 class="mt-5 text-xl font-medium text-ink">{{ t('shift.closedTitle') }}</h2>
        <p class="mt-2 text-sm text-muted">{{ t('shift.closedText') }}</p>
        <label class="mt-6 mb-2 block text-sm font-medium text-ink" for="opening-cash">{{ t('shift.openingCash') }}</label>
        <MoneyInput
            id="opening-cash"
            v-model="openingCash"
            autofocus
            @enter="open"
        />
        <el-button
            type="primary"
            class="mt-5! h-14! w-full! text-base! font-medium!"
            :loading="loading"
            @click="open"
        >
            {{ t('shift.open') }}
        </el-button>
    </div>
</template>
