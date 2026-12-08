import { defineStore } from 'pinia'
import { ref } from 'vue'
import { shiftsApi } from '../api'
import type { Shift } from '../api/types'

/** The single open shift (cash drawer) of the shop. */
export const useShiftStore = defineStore('shift', () => {
    const shift = ref<Shift | null>(null)
    const loaded = ref(false)

    async function refresh(): Promise<void> {
        shift.value = (await shiftsApi.current()).shift
        loaded.value = true
    }

    async function open(openingCash: number): Promise<void> {
        shift.value = (await shiftsApi.open(openingCash)).shift
    }

    async function cash(type: 'in' | 'out', amount: number, note: string): Promise<void> {
        shift.value = (await shiftsApi.cash(type, amount, note)).shift
    }

    async function close(countedCash: number, note: string): Promise<Shift> {
        const closed = await shiftsApi.close(countedCash, note)
        shift.value = null
        return closed
    }

    return { shift, loaded, refresh, open, cash, close }
})
