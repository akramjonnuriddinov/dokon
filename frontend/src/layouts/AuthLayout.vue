<!-- AuthLayout.vue — login and other pages without the app menu -->
<script setup lang="ts">
import LanguageSwitcher from '../components/LanguageSwitcher.vue'
import AppLogo from '../components/AppLogo.vue'
</script>

<template>
    <div class="flex min-h-dvh flex-col bg-surface">
        <header class="flex items-center justify-between p-4 sm:p-6">
            <AppLogo />
            <LanguageSwitcher class="bg-white" />
        </header>
        <main class="flex flex-1 items-start justify-center px-4 pb-10 sm:items-center sm:pb-20">
            <RouterView />
        </main>
    </div>
</template>
