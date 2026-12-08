const API_URL: string = import.meta.env.VITE_API_URL ?? ''
const SESSION_KEY = 'dokon-session'

/** Backend errors carry a code the UI translates (`errors.<code>`). */
export class ApiError extends Error {
    status: number
    code: string
    params: Record<string, unknown>
    fields: Record<string, string>

    constructor(status: number, code: string, params: Record<string, unknown> = {}, fields: Record<string, string> = {}) {
        super(code)
        this.status = status
        this.code = code
        this.params = params
        this.fields = fields
    }
}

export interface Session {
    access_token: string
    access_expires_at: string
    refresh_token: string
}

type Query = Record<string, string | number | boolean | undefined | null>

interface RequestOptions {
    method?: string
    body?: unknown
    query?: Query
    /** Return the raw Response (file downloads). */
    raw?: boolean
    /** Requests that must not trigger a token refresh (login, refresh itself). */
    anonymous?: boolean
}

let session: Session | null = loadSession()
let refreshing: Promise<boolean> | null = null
let unauthorizedHandler: (() => void) | null = null

function loadSession(): Session | null {
    try {
        const raw = localStorage.getItem(SESSION_KEY)
        return raw ? (JSON.parse(raw) as Session) : null
    } catch {
        return null
    }
}

export function getSession(): Session | null {
    return session
}

export function setSession(value: Session | null): void {
    session = value
    try {
        if (value) localStorage.setItem(SESSION_KEY, JSON.stringify(value))
        else localStorage.removeItem(SESSION_KEY)
    } catch {
        // storage unavailable
    }
}

export function onUnauthorized(handler: () => void): void {
    unauthorizedHandler = handler
}

function buildUrl(path: string, query?: Query): string {
    const params = new URLSearchParams()
    for (const [key, value] of Object.entries(query ?? {})) {
        if (value !== undefined && value !== null && value !== '') {
            params.set(key, String(value))
        }
    }
    const qs = params.toString()
    return `${API_URL}/api${path}${qs ? `?${qs}` : ''}`
}

/** Swaps the refresh token for a new pair; concurrent callers share one request. */
export function refreshSession(): Promise<boolean> {
    if (!session) return Promise.resolve(false)
    refreshing ??= (async () => {
        try {
            const res = await fetch(buildUrl('/auth/refresh'), {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ refresh_token: session?.refresh_token }),
            })
            if (!res.ok) {
                // Only a definite rejection ends the session; a network blip keeps it.
                if (res.status === 401) {
                    setSession(null)
                    unauthorizedHandler?.()
                }
                return false
            }
            const data = await res.json()
            setSession({
                access_token: data.access_token,
                access_expires_at: data.access_expires_at,
                refresh_token: data.refresh_token,
            })
            return true
        } catch {
            return false
        } finally {
            refreshing = null
        }
    })()
    return refreshing
}

function accessExpiringSoon(): boolean {
    if (!session) return false
    return new Date(session.access_expires_at).getTime() - Date.now() < 30_000
}

async function send(path: string, options: RequestOptions): Promise<Response> {
    const headers: Record<string, string> = {}
    let body: BodyInit | undefined

    if (options.body instanceof FormData) {
        body = options.body
    } else if (options.body !== undefined) {
        headers['Content-Type'] = 'application/json'
        body = JSON.stringify(options.body)
    }
    if (session && !options.anonymous) {
        headers.Authorization = `Bearer ${session.access_token}`
    }
    try {
        return await fetch(buildUrl(path, options.query), {
            method: options.method ?? 'GET',
            headers,
            body,
        })
    } catch {
        throw new ApiError(0, 'network')
    }
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
    if (!options.anonymous && accessExpiringSoon()) {
        await refreshSession()
    }

    let response = await send(path, options)
    if (response.status === 401 && session && !options.anonymous) {
        if (await refreshSession()) {
            response = await send(path, options)
        }
    }

    if (!response.ok) {
        let code = 'internal'
        let params: Record<string, unknown> = {}
        let fields: Record<string, string> = {}
        try {
            const data = await response.json()
            code = data.error?.code ?? code
            params = data.error?.params ?? {}
            fields = data.error?.fields ?? {}
        } catch {
            // non-JSON error body
        }
        if (response.status === 401 && !options.anonymous) {
            setSession(null)
            unauthorizedHandler?.()
        }
        throw new ApiError(response.status, code, params, fields)
    }

    if (options.raw) {
        return response as T
    }
    if (response.status === 204) {
        return undefined as T
    }
    return (await response.json()) as T
}
