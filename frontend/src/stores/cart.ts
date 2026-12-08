import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import type { Product, Unit } from '../api/types'
import { lineTotal } from '../utils/format'

const STORAGE_KEY = 'dokon-cart'

export interface CartLine {
    product_id: number
    name: string
    unit: Unit
    price: number
    quantity: number
    /** Stock when added, to warn about selling more than is on the shelf. */
    stock: number
}

function load(): CartLine[] {
    try {
        const raw = localStorage.getItem(STORAGE_KEY)
        const parsed = raw ? JSON.parse(raw) : []
        return Array.isArray(parsed) ? parsed : []
    } catch {
        return []
    }
}

/** The checkout basket; kept in storage so a reload does not lose a sale in progress. */
export const useCartStore = defineStore('cart', () => {
    const lines = ref<CartLine[]>(load())

    watch(
        lines,
        (value) => {
            try {
                localStorage.setItem(STORAGE_KEY, JSON.stringify(value))
            } catch {
                // storage unavailable
            }
        },
        { deep: true }
    )

    const total = computed(() => lines.value.reduce((sum, l) => sum + lineTotal(l.price, l.quantity), 0))
    const count = computed(() => lines.value.length)

    function add(product: Product, quantity = 1): void {
        const existing = lines.value.find((l) => l.product_id === product.id)
        if (existing) {
            existing.quantity = round(existing.quantity + quantity)
            existing.price = product.sell_price
            // Move the line to the top so the seller sees what changed.
            lines.value = [existing, ...lines.value.filter((l) => l !== existing)]
            return
        }
        lines.value.unshift({
            product_id: product.id,
            name: product.name,
            unit: product.unit,
            price: product.sell_price,
            quantity: round(quantity),
            stock: product.stock,
        })
    }

    function setQuantity(productId: number, quantity: number): void {
        const line = lines.value.find((l) => l.product_id === productId)
        if (!line) return
        if (quantity <= 0) remove(productId)
        else line.quantity = round(quantity)
    }

    function remove(productId: number): void {
        lines.value = lines.value.filter((l) => l.product_id !== productId)
    }

    function clear(): void {
        lines.value = []
    }

    /** Applies fresh prices from the server (after a "total_changed" refusal). */
    function updatePrices(products: Product[]): void {
        for (const p of products) {
            const line = lines.value.find((l) => l.product_id === p.id)
            if (line) {
                line.price = p.sell_price
                line.stock = p.stock
                line.name = p.name
            }
        }
    }

    return { lines, total, count, add, setQuantity, remove, clear, updatePrices }
})

function round(q: number): number {
    return Math.round(q * 1000) / 1000
}
