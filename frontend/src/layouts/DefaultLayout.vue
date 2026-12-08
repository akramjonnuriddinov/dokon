<!-- DefaultLayout.vue — app shell: sidebar on desktop, bottom bar on phones -->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
    Goods,
    MoreFilled,
    Notebook,
    Setting,
    ShoppingCart,
    Tickets,
    TrendCharts,
    Van,
    Wallet,
} from '@element-plus/icons-vue'
import AppLogo from '../components/AppLogo.vue'
import LanguageSwitcher from '../components/LanguageSwitcher.vue'
import { useAuthStore } from '../stores/auth'
import { useShiftStore } from '../stores/shift'
import { useShopStore } from '../stores/shop'
import { applyDocumentTitle } from '../router'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const shiftStore = useShiftStore()
const shop = useShopStore()

const drawerOpen = ref(false)

const alertCount = computed(() => shop.alerts.low_stock + shop.alerts.expiring)

const items = computed(() =>
    [
        { to: '/', label: t('nav.checkout'), icon: ShoppingCart, badge: 0, owner: false },
        { to: '/sales', label: t('nav.sales'), icon: Tickets, badge: 0, owner: false },
        { to: '/customers', label: t('nav.customers'), icon: Notebook, badge: 0, owner: false },
        { to: '/products', label: t('nav.products'), icon: Goods, badge: alertCount.value, owner: false },
        { to: '/receipts', label: t('nav.receipts'), icon: Van, badge: 0, owner: false },
        { to: '/shift', label: t('nav.shift'), icon: Wallet, badge: 0, owner: false },
        { to: '/reports', label: t('nav.reports'), icon: TrendCharts, badge: 0, owner: true },
        { to: '/settings', label: t('nav.settings'), icon: Setting, badge: 0, owner: true },
    ].filter((item) => !item.owner || auth.isOwner)
)

const bottomItems = computed(() => items.value.filter((i) => ['/', '/customers', '/products', '/shift'].includes(i.to)))

const activePath = computed(() => {
    const match = [...items.value]
        .sort((a, b) => b.to.length - a.to.length)
        .find((item) => route.path === item.to || (item.to !== '/' && route.path.startsWith(`${item.to}/`)))
    return match?.to ?? ''
})

const pageTitle = computed(() => (route.meta.title ? t(route.meta.title) : ''))
const shopName = computed(() => shop.settings.shop_name || t('app.tagline'))

onMounted(async () => {
    auth.refreshMe()
    await shop.loadSettings()
    applyDocumentTitle()
})

watch(
    () => route.fullPath,
    () => {
        drawerOpen.value = false
        shop.refreshAlerts()
        shiftStore.refresh().catch(() => undefined)
    },
    { immediate: true }
)

async function onCommand(command: string | number | object): Promise<void> {
    if (command === 'logout') {
        await auth.logout()
        router.replace({ name: 'login' })
    } else if (command === 'settings') {
        router.push('/settings')
    }
}
</script>

<template>
    <div class="min-h-dvh bg-surface">
        <!-- Sidebar (desktop) -->
        <aside class="fixed inset-y-0 left-0 z-30 hidden w-60 flex-col border-r border-line bg-white lg:flex">
            <RouterLink
                to="/"
                class="flex h-[72px] shrink-0 items-center border-b border-line px-5"
            >
                <AppLogo :subtitle="shopName" />
            </RouterLink>
            <nav
                :aria-label="t('nav.label')"
                class="flex-1 space-y-1 overflow-y-auto p-3"
            >
                <RouterLink
                    v-for="item in items"
                    :key="item.to"
                    :to="item.to"
                    class="flex h-12 items-center gap-3 rounded-lg px-3 text-[15px] transition-colors"
                    :class="activePath === item.to ? 'bg-brand-soft font-medium text-brand' : 'text-muted hover:bg-surface hover:text-ink'"
                >
                    <el-icon :size="20"><component :is="item.icon" /></el-icon>
                    <span class="flex-1">{{ item.label }}</span>
                    <span
                        v-if="item.badge > 0"
                        class="flex h-5 min-w-5 items-center justify-center rounded-full bg-warn px-1.5 text-[11px] font-medium text-white"
                    >
                        {{ item.badge > 99 ? '99+' : item.badge }}
                    </span>
                </RouterLink>
            </nav>
        </aside>

        <!-- Full menu (phones and tablets) -->
        <el-drawer
            v-model="drawerOpen"
            direction="ltr"
            size="280px"
            :with-header="false"
        >
            <div class="mb-4 border-b border-line pb-4">
                <AppLogo :subtitle="shopName" />
            </div>
            <nav class="space-y-1">
                <RouterLink
                    v-for="item in items"
                    :key="item.to"
                    :to="item.to"
                    class="flex h-12 items-center gap-3 rounded-lg px-3 text-[15px]"
                    :class="activePath === item.to ? 'bg-brand-soft font-medium text-brand' : 'text-ink'"
                >
                    <el-icon :size="20"><component :is="item.icon" /></el-icon>
                    <span class="flex-1">{{ item.label }}</span>
                    <span
                        v-if="item.badge > 0"
                        class="flex h-5 min-w-5 items-center justify-center rounded-full bg-warn px-1.5 text-[11px] font-medium text-white"
                    >
                        {{ item.badge }}
                    </span>
                </RouterLink>
            </nav>
        </el-drawer>

        <div class="pb-[calc(64px+env(safe-area-inset-bottom))] lg:pb-0 lg:pl-60">
            <!-- Topbar -->
            <header class="sticky top-0 z-20 flex h-16 items-center gap-2 border-b border-line bg-white px-3 sm:gap-3 sm:px-6 lg:h-[72px]">
                <h1 class="min-w-0 truncate text-lg font-medium text-ink">{{ pageTitle }}</h1>

                <div class="ml-auto flex items-center gap-2 sm:gap-3">
                    <RouterLink
                        to="/shift"
                        class="hidden h-11 items-center gap-2 rounded-lg border px-3 text-sm sm:flex"
                        :class="shiftStore.shift ? 'border-paid/30 bg-paid-soft text-paid' : 'border-line text-muted hover:border-brand'"
                    >
                        <span
                            class="size-2 rounded-full"
                            :class="shiftStore.shift ? 'bg-paid' : 'bg-slate-300'"
                            aria-hidden="true"
                        />
                        {{ shiftStore.shift ? t('shift.current') : t('shift.closedTitle') }}
                    </RouterLink>
                    <LanguageSwitcher />
                    <el-dropdown
                        trigger="click"
                        @command="onCommand"
                    >
                        <button
                            type="button"
                            class="flex h-11 cursor-pointer items-center gap-2 rounded-lg border border-line px-2 text-sm text-ink hover:border-brand sm:pr-3"
                        >
                            <span class="flex size-7 items-center justify-center rounded-md bg-brand text-xs font-semibold text-white uppercase">
                                {{ (auth.user?.name ?? '?').slice(0, 1) }}
                            </span>
                            <span class="hidden max-w-32 truncate sm:inline">{{ auth.user?.name }}</span>
                        </button>
                        <template #dropdown>
                            <el-dropdown-menu>
                                <li class="px-4 pt-2 pb-1 text-xs text-muted">
                                    {{ auth.user?.name }} · {{ auth.user ? t(`roles.${auth.user.role}`) : '' }}
                                </li>
                                <el-dropdown-item
                                    v-if="auth.isOwner"
                                    command="settings"
                                >
                                    {{ t('nav.settings') }}
                                </el-dropdown-item>
                                <el-dropdown-item
                                    command="logout"
                                    divided
                                >
                                    {{ auth.isOwner ? t('common.logout') : t('common.switchUser') }}
                                </el-dropdown-item>
                            </el-dropdown-menu>
                        </template>
                    </el-dropdown>
                </div>
            </header>

            <main class="mx-auto max-w-[1400px] p-3 sm:p-6 lg:p-8">
                <RouterView />
            </main>
        </div>

        <!-- Bottom bar (phones and tablets) -->
        <nav
            :aria-label="t('nav.label')"
            class="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t border-line bg-white pb-[env(safe-area-inset-bottom)] lg:hidden"
        >
            <RouterLink
                v-for="item in bottomItems"
                :key="item.to"
                :to="item.to"
                class="relative flex h-16 flex-col items-center justify-center gap-1 text-[11px]"
                :class="activePath === item.to ? 'font-medium text-brand' : 'text-muted'"
            >
                <el-icon :size="22"><component :is="item.icon" /></el-icon>
                <span class="max-w-full truncate px-1">{{ item.label }}</span>
                <span
                    v-if="item.badge > 0"
                    class="absolute top-1.5 left-1/2 ml-2 flex h-4 min-w-4 items-center justify-center rounded-full bg-warn px-1 text-[10px] font-medium text-white"
                >
                    {{ item.badge > 99 ? '99+' : item.badge }}
                </span>
            </RouterLink>
            <button
                type="button"
                class="flex h-16 cursor-pointer flex-col items-center justify-center gap-1 text-[11px] text-muted"
                :aria-label="t('nav.openMenu')"
                @click="drawerOpen = true"
            >
                <el-icon :size="22"><MoreFilled /></el-icon>
                <span>{{ t('nav.more') }}</span>
            </button>
        </nav>
    </div>
</template>
