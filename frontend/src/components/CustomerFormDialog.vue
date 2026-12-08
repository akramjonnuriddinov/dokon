<!-- CustomerFormDialog.vue — create or edit a customer -->
<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FormInstance, FormItemRule } from 'element-plus'
import { customersApi } from '../api'
import type { Customer } from '../api/types'
import PhoneInput from './PhoneInput.vue'
import { toLocalPhone } from '../utils/format'
import { showError } from '../utils/errors'

const props = defineProps<{ modelValue: boolean; customer?: Customer | null; initialName?: string }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; saved: [customer: Customer] }>()

const { t, locale } = useI18n()
const formRef = ref<FormInstance>()
const saving = ref(false)
const form = reactive({ name: '', phone: '', note: '' })

watch(
    () => props.modelValue,
    (open) => {
        if (!open) return
        form.name = props.customer?.name ?? props.initialName ?? ''
        form.phone = toLocalPhone(props.customer?.phone ?? null)
        form.note = props.customer?.note ?? ''
        formRef.value?.clearValidate()
    }
)

const rules = computed(() => {
    void locale.value
    return {
        name: [{ required: true, whitespace: true, message: t('customers.form.nameRequired'), trigger: 'blur' }],
        phone: [
            {
                validator: (_r: unknown, value: string, cb: (e?: Error) => void) => {
                    const digits = value.replace(/\D/g, '')
                    cb(digits.length === 0 || digits.length === 9 ? undefined : new Error(t('customers.form.phoneInvalid')))
                },
                trigger: 'blur',
            },
        ] as FormItemRule[],
    }
})

async function save(): Promise<void> {
    if (!(await formRef.value?.validate().catch(() => false))) return
    saving.value = true
    const digits = form.phone.replace(/\D/g, '')
    const input = { name: form.name.trim(), phone: digits ? `+998${digits}` : null, note: form.note.trim() }
    try {
        const saved = props.customer
            ? await customersApi.update(props.customer.id, input)
            : await customersApi.create(input)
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
        :title="customer ? t('customers.form.editTitle') : t('customers.form.title')"
        width="min(460px, 94vw)"
        align-center
        append-to-body
        @update:model-value="emit('update:modelValue', $event)"
    >
        <el-form
            ref="formRef"
            :model="form"
            :rules="rules"
            label-position="top"
            @submit.prevent="save"
        >
            <el-form-item
                :label="t('customers.form.name')"
                prop="name"
            >
                <el-input
                    v-model="form.name"
                    :placeholder="t('customers.form.namePlaceholder')"
                    maxlength="120"
                    autofocus
                />
            </el-form-item>
            <el-form-item
                :label="`${t('customers.form.phone')} (${t('common.optional')})`"
                prop="phone"
            >
                <PhoneInput v-model="form.phone" />
            </el-form-item>
            <el-form-item :label="`${t('customers.form.note')} (${t('common.optional')})`">
                <el-input
                    v-model="form.note"
                    type="textarea"
                    :rows="2"
                    maxlength="500"
                    :placeholder="t('customers.form.notePlaceholder')"
                />
            </el-form-item>
            <button
                type="submit"
                class="hidden"
            />
        </el-form>
        <template #footer>
            <el-button @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</el-button>
            <el-button
                type="primary"
                :loading="saving"
                @click="save"
            >
                {{ t('common.save') }}
            </el-button>
        </template>
    </el-dialog>
</template>
