<!-- ImportDialog.vue — upload a CSV saved from Excel; shows what was added and which lines failed -->
<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { productsApi } from '../../../api'
import type { BulkResult } from '../../../api/types'
import { showError } from '../../../utils/errors'
import { bulkErrorText } from '../bulkErrors'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; imported: [] }>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement>()
const loading = ref(false)
const result = ref<BulkResult | null>(null)

watch(
    () => props.modelValue,
    (open) => {
        if (open) result.value = null
    }
)

async function onFile(e: Event): Promise<void> {
    const file = (e.target as HTMLInputElement).files?.[0]
    if (!file) return
    loading.value = true
    try {
        result.value = await productsApi.importCsv(file)
        if (result.value.created + result.value.updated > 0) emit('imported')
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
        if (fileInput.value) fileInput.value.value = ''
    }
}
</script>

<template>
    <el-dialog
        :model-value="modelValue"
        :title="t('products.importTitle')"
        width="min(520px, 94vw)"
        align-center
        @update:model-value="emit('update:modelValue', $event)"
    >
        <p class="-mt-2 text-sm leading-6 text-muted">{{ t('products.importText') }}</p>

        <input
            ref="fileInput"
            type="file"
            accept=".csv,text/csv"
            class="hidden"
            @change="onFile"
        >
        <el-button
            type="primary"
            class="mt-5! h-12! w-full!"
            :loading="loading"
            @click="fileInput?.click()"
        >
            {{ t('products.chooseFile') }}
        </el-button>

        <div
            v-if="result"
            class="mt-5"
        >
            <p class="rounded-lg bg-paid-soft px-4 py-3 text-sm font-medium text-paid">
                {{ t('products.importResult', { created: result.created, updated: result.updated }) }}
            </p>
            <template v-if="result.errors.length">
                <p class="mt-4 mb-2 text-sm font-medium text-debt">{{ t('products.importErrors') }}</p>
                <ul class="max-h-48 space-y-1 overflow-y-auto text-sm text-ink">
                    <li
                        v-for="e in result.errors"
                        :key="e.row"
                    >
                        {{ t('products.rowError', { row: e.row, error: bulkErrorText(e) }) }}
                    </li>
                </ul>
            </template>
        </div>
    </el-dialog>
</template>
