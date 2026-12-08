<!-- AppLogo.vue -->
<script setup lang="ts">
defineProps<{ subtitle?: string }>()
</script>

<template>
    <span class="flex min-w-0 items-center gap-2.5 text-ink">
        <span
            class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand text-white"
            aria-hidden="true"
        >
            <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <path d="M3.5 9.5 5 4h14l1.5 5.5M3.5 9.5h17M3.5 9.5c0 1.4 1.2 2.5 2.8 2.5s2.8-1.1 2.8-2.5c0 1.4 1.2 2.5 2.9 2.5s2.9-1.1 2.9-2.5c0 1.4 1.2 2.5 2.8 2.5s2.8-1.1 2.8-2.5M5 12v8h14v-8M10 20v-5h4v5" />
            </svg>
        </span>
        <span class="min-w-0 leading-tight">
            <span class="block text-xl font-semibold tracking-tight">Do‘<span class="text-brand">kon</span></span>
            <span
                v-if="subtitle"
                class="block truncate text-xs text-muted"
            >{{ subtitle }}</span>
        </span>
    </span>
</template>
