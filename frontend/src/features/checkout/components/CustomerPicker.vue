<!-- CustomerPicker.vue — find a customer for a debt sale, or add one on the spot -->
<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Search } from '@element-plus/icons-vue'
import { customersApi } from '../../../api'
import type { Customer } from '../../../api/types'
import CustomerFormDialog from '../../../components/CustomerFormDialog.vue'
import { formatPhone } from '../../../utils/format'
import { useFormat } from '../../../utils/useFormat'

const props = defineProps<{ modelValue: Customer | null }>()
const emit = defineEmits<{ 'update:modelValue': [customer: Customer | null] }>()

const { t } = useI18n()
const { money } = useFormat()

const q = ref('')
const list = ref<Customer[]>([])
const loading = ref(false)
const formOpen = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

async function load(): Promise<void> {
    loading.value = true
    try {
        list.value = (await customersApi.list({ q: q.value.trim(), sort: 'name', limit: 30 })).items
    } catch {
        list.value = []
    } finally {
        loading.value = false
    }
}

onMounted(load)
watch(q, () => {
    clearTimeout(timer)
    timer = setTimeout(load, 200)
})

function created(customer: Customer): void {
    emit('update:modelValue', customer)
    list.value = [customer, ...list.value]
}
</script>

<template>
    <div>
        <div class="flex gap-2">
            <el-input
                v-model="q"
                :placeholder="t('checkout.customerSearch')"
                :prefix-icon="Search"
                clearable
            />
            <el-button
                :icon="Plus"
                @click="formOpen = true"
            >
                <span class="hidden sm:inline">{{ t('checkout.newCustomer') }}</span>
            </el-button>
        </div>

        <div
            v-loading="loading"
            class="mt-3 max-h-64 overflow-y-auto rounded-lg border border-line"
        >
            <p
                v-if="!loading && list.length === 0"
                class="px-4 py-6 text-center text-sm text-muted"
            >
                {{ t('common.nothingFound') }}
            </p>
            <button
                v-for="c in list"
                :key="c.id"
                type="button"
                class="flex w-full cursor-pointer items-center gap-3 border-b border-line px-4 py-3 text-left last:border-b-0"
                :class="props.modelValue?.id === c.id ? 'bg-brand-soft' : 'hover:bg-surface'"
                @click="emit('update:modelValue', c)"
            >
                <span
                    class="flex size-5 shrink-0 items-center justify-center rounded-full border-2"
                    :class="props.modelValue?.id === c.id ? 'border-brand bg-brand' : 'border-line'"
                    aria-hidden="true"
                >
                    <span
                        v-if="props.modelValue?.id === c.id"
                        class="size-2 rounded-full bg-white"
                    />
                </span>
                <span class="min-w-0 flex-1">
                    <span class="block truncate font-medium text-ink">{{ c.name }}</span>
                    <span
                        v-if="c.phone"
                        class="block text-xs text-muted"
                    >{{ formatPhone(c.phone) }}</span>
                </span>
                <span
                    v-if="c.balance > 0"
                    class="num shrink-0 text-sm font-medium text-debt"
                >{{ money(c.balance) }}</span>
            </button>
        </div>

        <CustomerFormDialog
            v-model="formOpen"
            :initial-name="q"
            @saved="created"
        />
    </div>
</template>
