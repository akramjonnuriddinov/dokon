import { defineStore } from 'pinia'
import { ref } from 'vue'
import { reportsApi, settingsApi } from '../api'
import type { Alerts, Settings } from '../api/types'

/** Shop settings and the stock alert badges shown in the menu. */
export const useShopStore = defineStore('shop', () => {
    const settings = ref<Settings>({})
    const alerts = ref<Alerts>({ low_stock: 0, expiring: 0 })

    async function loadSettings(): Promise<void> {
        try {
            settings.value = await settingsApi.get()
        } catch {
            // the shop name is decoration
        }
    }

    async function refreshAlerts(): Promise<void> {
        try {
            alerts.value = await reportsApi.alerts()
        } catch {
            // badges are best-effort
        }
    }

    function setSettings(value: Settings): void {
        settings.value = value
    }

    return { settings, alerts, loadSettings, refreshAlerts, setSettings }
})
