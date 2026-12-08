/**
 * Random id for idempotent requests. crypto.randomUUID only exists in secure
 * contexts, and the shop may open the app over plain http on the local network.
 */
export function uid(): string {
    const bytes = new Uint8Array(16)
    crypto.getRandomValues(bytes)
    return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}
