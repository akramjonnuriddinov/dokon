<!-- MoneyInput.vue — so'm amount with thousand separators, digits only -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatNumber } from '../utils/format'

const props = defineProps<{
    modelValue: number | null
    placeholder?: string
    autofocus?: boolean
    disabled?: boolean
    id?: string
}>()

const emit = defineEmits<{ 'update:modelValue': [value: number | null]; enter: [] }>()

const { locale } = useI18n()
const inputRef = ref<{ focus: () => void; select: () => void }>()

const display = computed(() => (props.modelValue === null ? '' : formatNumber(props.modelValue)))
const suffix = computed(() => (locale.value === 'ru' ? 'сум' : 'so‘m'))

function onInput(value: string): void {
    const digits = value.replace(/\D/g, '').slice(0, 12)
    emit('update:modelValue', digits === '' ? null : Number(digits))
}

defineExpose({
    focus: () => inputRef.value?.focus(),
    select: () => inputRef.value?.select(),
})
</script>

<template>
    <el-input
        :id="id"
        ref="inputRef"
        :model-value="display"
        inputmode="numeric"
        autocomplete="off"
        :placeholder="placeholder ?? '0'"
        :autofocus="autofocus"
        :disabled="disabled"
        class="num"
        @update:model-value="onInput"
        @keydown.enter.prevent="emit('enter')"
    >
        <template #suffix>{{ suffix }}</template>
    </el-input>
</template>
