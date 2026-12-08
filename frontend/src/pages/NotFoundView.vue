<!-- NotFoundView.vue -->
<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
    <div class="w-full max-w-md rounded-2xl border border-line bg-white p-8 text-center">
        <p class="text-5xl font-semibold tracking-tight text-brand">404</p>
        <h1 class="mt-4 text-xl font-medium text-ink">{{ t('notFound.title') }}</h1>
        <p class="mt-2 text-sm text-muted">{{ t('notFound.text') }}</p>
        <RouterLink
            to="/"
            class="mt-6 inline-flex h-11 items-center rounded-lg bg-brand px-5 text-sm font-medium text-white hover:bg-brand-hover"
        >
            {{ t('notFound.home') }}
        </RouterLink>
    </div>
</template>
