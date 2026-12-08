import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authApi } from '../api'
import { getSession, setSession } from '../api/http'
import type { AuthResponse, Locale, User } from '../api/types'
import { setLocale } from '../i18n'

const USER_KEY = 'dokon-user'

function loadUser(): User | null {
    try {
        const raw = localStorage.getItem(USER_KEY)
        return raw && getSession() ? (JSON.parse(raw) as User) : null
    } catch {
        return null
    }
}

export const useAuthStore = defineStore('auth', () => {
    const user = ref<User | null>(loadUser())
    const isAuthenticated = computed(() => user.value !== null)
    const isOwner = computed(() => user.value?.role === 'owner')

    function setUser(value: User | null): void {
        user.value = value
        try {
            if (value) localStorage.setItem(USER_KEY, JSON.stringify(value))
            else localStorage.removeItem(USER_KEY)
        } catch {
            // storage unavailable
        }
    }

    function start(res: AuthResponse): void {
        setSession({
            access_token: res.access_token,
            access_expires_at: res.access_expires_at,
            refresh_token: res.refresh_token,
        })
        setUser(res.user)
        setLocale(res.user.locale)
    }

    async function loginOwner(username: string, password: string): Promise<void> {
        start(await authApi.login(username, password))
    }

    async function loginPin(userId: number, pin: string): Promise<void> {
        start(await authApi.loginPin(userId, pin))
    }

    /** Refreshes the profile (name, role) in the background. */
    async function refreshMe(): Promise<void> {
        if (!getSession()) return
        try {
            setUser(await authApi.me())
        } catch {
            // the http layer handles expired sessions
        }
    }

    async function changeLocale(locale: Locale): Promise<void> {
        setLocale(locale)
        if (!user.value) return
        setUser({ ...user.value, locale })
        await authApi.setLocale(locale).catch(() => undefined)
    }

    async function logout(): Promise<void> {
        const session = getSession()
        setSession(null)
        setUser(null)
        if (session) await authApi.logout(session.refresh_token).catch(() => undefined)
    }

    /** Called when the server rejected the session. */
    function forget(): void {
        setSession(null)
        setUser(null)
    }

    return { user, isAuthenticated, isOwner, loginOwner, loginPin, refreshMe, changeLocale, logout, forget }
})
