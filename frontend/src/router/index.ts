import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import DefaultLayout from '../layouts/DefaultLayout.vue'
import AuthLayout from '../layouts/AuthLayout.vue'
import { i18n } from '../i18n'
import { useAuthStore } from '../stores/auth'
import { useShopStore } from '../stores/shop'

declare module 'vue-router' {
    interface RouteMeta {
        title?: string
        requiresAuth?: boolean
        ownerOnly?: boolean
    }
}

const routes: RouteRecordRaw[] = [
    {
        path: '/login',
        component: AuthLayout,
        children: [
            {
                name: 'login',
                path: '',
                component: () => import('../pages/LoginView.vue'),
                meta: { title: 'login.title' },
            },
        ],
    },
    {
        path: '/',
        component: DefaultLayout,
        meta: { requiresAuth: true },
        children: [
            {
                name: 'checkout',
                path: '',
                component: () => import('../pages/CheckoutView.vue'),
                meta: { title: 'nav.checkout' },
            },
            {
                name: 'sales',
                path: 'sales',
                component: () => import('../pages/SalesView.vue'),
                meta: { title: 'nav.sales' },
            },
            {
                name: 'customers',
                path: 'customers',
                component: () => import('../pages/CustomersView.vue'),
                meta: { title: 'customers.title' },
            },
            {
                name: 'customer',
                path: 'customers/:id(\\d+)',
                component: () => import('../pages/CustomerView.vue'),
                meta: { title: 'customers.title' },
            },
            {
                name: 'products',
                path: 'products',
                component: () => import('../pages/ProductsView.vue'),
                meta: { title: 'nav.products' },
            },
            {
                name: 'products-bulk',
                path: 'products/bulk',
                component: () => import('../pages/ProductsBulkView.vue'),
                meta: { title: 'products.bulkTitle', ownerOnly: true },
            },
            {
                name: 'receipts',
                path: 'receipts',
                component: () => import('../pages/ReceiptsView.vue'),
                meta: { title: 'nav.receipts' },
            },
            {
                name: 'receipt-new',
                path: 'receipts/new',
                component: () => import('../pages/ReceiptNewView.vue'),
                meta: { title: 'receipts.new' },
            },
            {
                name: 'shift',
                path: 'shift',
                component: () => import('../pages/ShiftView.vue'),
                meta: { title: 'nav.shift' },
            },
            {
                name: 'reports',
                path: 'reports',
                component: () => import('../pages/ReportsView.vue'),
                meta: { title: 'nav.reports', ownerOnly: true },
            },
            {
                name: 'settings',
                path: 'settings',
                component: () => import('../pages/SettingsView.vue'),
                meta: { title: 'nav.settings', ownerOnly: true },
            },
        ],
    },
    {
        path: '/:pathMatch(.*)*',
        component: AuthLayout,
        children: [
            {
                name: 'not-found',
                path: '',
                component: () => import('../pages/NotFoundView.vue'),
                meta: { title: 'notFound.title' },
            },
        ],
    },
]

export const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior(to, from, saved) {
        if (saved) return saved
        if (to.path === from.path) return false
        return { top: 0 }
    },
})

router.beforeEach((to) => {
    const auth = useAuthStore()
    if (to.meta.requiresAuth && !auth.isAuthenticated) {
        return { name: 'login', query: to.fullPath === '/' ? {} : { redirect: to.fullPath } }
    }
    if (to.name === 'login' && auth.isAuthenticated) {
        return { name: 'checkout' }
    }
    if (to.meta.ownerOnly && !auth.isOwner) {
        return { name: 'checkout' }
    }
})

// A stale/missing lazy chunk (new deploy, dev re-bundle) would leave a blank
// page — reload the target route once instead.
router.onError((error: Error, to) => {
    const isChunkError = /dynamically imported module|Importing a module script failed/i.test(error?.message ?? '')
    if (!isChunkError) return
    const key = `chunk-reload:${to.fullPath}`
    if (sessionStorage.getItem(key)) return
    sessionStorage.setItem(key, '1')
    window.location.assign(to.fullPath)
})

router.afterEach((to) => sessionStorage.removeItem(`chunk-reload:${to.fullPath}`))

export function applyDocumentTitle(): void {
    const route = router.currentRoute.value
    const t = i18n.global.t
    const base = useShopStore().settings.shop_name || t('app.name')
    document.title = route.meta.title ? `${t(route.meta.title)} — ${base}` : base
}

router.afterEach(() => applyDocumentTitle())
