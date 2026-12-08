<!-- PinPad.vue — big touch keypad with dots, also accepts the keyboard -->
<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
    defineProps<{ modelValue: string; length?: number; disabled?: boolean; /** Bump to shake the dots (wrong PIN). */ shake?: number }>(),
    { length: 6, shake: 0 }
)

const emit = defineEmits<{ 'update:modelValue': [value: string]; submit: [] }>()

const { t } = useI18n()

function press(key: string): void {
    if (props.disabled) return
    if (key === 'back') {
        emit('update:modelValue', props.modelValue.slice(0, -1))
        return
    }
    if (key === 'ok') {
        if (props.modelValue.length >= 4) emit('submit')
        return
    }
    if (props.modelValue.length < props.length) {
        emit('update:modelValue', props.modelValue + key)
    }
}

function onKey(e: KeyboardEvent): void {
    if (/^\d$/.test(e.key)) press(e.key)
    else if (e.key === 'Backspace') press('back')
    else if (e.key === 'Enter') press('ok')
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

const keys = ['1', '2', '3', '4', '5', '6', '7', '8', '9', 'back', '0', 'ok']
</script>

<template>
    <div class="mx-auto w-full max-w-xs">
        <div
            :key="shake"
            class="mb-6 flex h-6 items-center justify-center gap-3"
            :class="shake ? 'shake' : ''"
            aria-hidden="true"
        >
            <span
                v-for="i in length"
                :key="i"
                class="size-3.5 rounded-full border-2 transition-colors"
                :class="i <= modelValue.length ? 'border-brand bg-brand' : 'border-line bg-white'"
            />
        </div>
        <div class="grid grid-cols-3 gap-3">
            <button
                v-for="key in keys"
                :key="key"
                type="button"
                :disabled="disabled"
                :aria-label="key === 'back' ? t('login.erase') : key === 'ok' ? t('login.submit') : key"
                class="flex h-16 cursor-pointer items-center justify-center rounded-2xl text-2xl font-medium transition-colors select-none disabled:cursor-not-allowed disabled:opacity-50"
                :class="
                    key === 'ok'
                        ? 'bg-brand text-white hover:bg-brand-hover active:bg-brand-hover'
                        : 'border border-line bg-white text-ink hover:border-brand active:bg-brand-soft'
                "
                @click="press(key)"
            >
                <svg
                    v-if="key === 'back'"
                    class="size-7"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                >
                    <path d="M21 5H9l-6 7 6 7h12a1 1 0 0 0 1-1V6a1 1 0 0 0-1-1ZM17 9l-6 6M11 9l6 6" />
                </svg>
                <svg
                    v-else-if="key === 'ok'"
                    class="size-7"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                >
                    <path d="M5 12h14M13 6l6 6-6 6" />
                </svg>
                <template v-else>{{ key }}</template>
            </button>
        </div>
    </div>
</template>

<style scoped>
.shake {
    animation: shake 0.3s;
}

@keyframes shake {
    0%,
    100% {
        transform: translateX(0);
    }
    25% {
        transform: translateX(-6px);
    }
    75% {
        transform: translateX(6px);
    }
}
</style>
