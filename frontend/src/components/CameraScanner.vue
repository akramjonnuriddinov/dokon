<!-- CameraScanner.vue — full-screen camera that reads barcodes with the phone's back camera -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { beep, cameraAvailable, cameraBlockedByHttp, getDetector, type Detector } from '../utils/barcode'

const props = defineProps<{
    modelValue: boolean
    /** Keep the camera open after a read (checkout: scan item after item). */
    continuous?: boolean
    /** Result of the last read, shown over the picture ("Kola qo‘shildi"). */
    status?: { text: string; ok: boolean } | null
}>()

const emit = defineEmits<{ 'update:modelValue': [open: boolean]; detect: [code: string] }>()

const { t } = useI18n()

const videoRef = ref<HTMLVideoElement>()
const error = ref('')
const starting = ref(false)
const torchSupported = ref(false)
const torchOn = ref(false)

let stream: MediaStream | null = null
let detector: Detector | null = null
let timer: ReturnType<typeof setTimeout> | undefined
let running = false
let lastCode = ''
let lastAt = 0

// Same code again within this window is the same item still in view.
const REPEAT_MS = 2000

const fileInput = ref<HTMLInputElement>()
const reading = ref(false)
// Messages from reading a picture; otherwise the parent's status is shown.
const localStatus = ref<{ text: string; ok: boolean } | null>(null)
let localTimer: ReturnType<typeof setTimeout> | undefined

const shownStatus = computed(() => localStatus.value ?? props.status ?? null)
const statusClass = computed(() => (shownStatus.value?.ok === false ? 'bg-debt' : 'bg-paid'))

function flash(text: string, ok: boolean): void {
    localStatus.value = { text, ok }
    clearTimeout(localTimer)
    localTimer = setTimeout(() => (localStatus.value = null), 2500)
}

/** Read a barcode from a photo or screenshot (no camera, or testing on a computer). */
async function readImage(e: Event): Promise<void> {
    const input = e.target as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    reading.value = true
    try {
        const [found, bitmap] = await Promise.all([getDetector(), createImageBitmap(file)])
        const result = await found.detect(bitmap)
        bitmap.close()
        const code = result[0]?.rawValue?.trim()
        if (!code) {
            beep(false)
            flash(t('scanner.imageNoCode'), false)
            return
        }
        localStatus.value = null
        lastCode = code
        lastAt = Date.now()
        beep(true)
        emit('detect', code)
    } catch {
        beep(false)
        flash(t('scanner.imageFailed'), false)
    } finally {
        reading.value = false
    }
}

async function start(): Promise<void> {
    error.value = ''
    torchOn.value = false
    torchSupported.value = false
    if (!cameraAvailable()) {
        error.value = cameraBlockedByHttp() ? t('scanner.insecure') : t('scanner.noCamera')
        return
    }
    starting.value = true
    try {
        stream = await navigator.mediaDevices.getUserMedia({
            audio: false,
            video: { facingMode: { ideal: 'environment' }, width: { ideal: 1280 }, height: { ideal: 720 } },
        })
        await nextTick()
        const video = videoRef.value
        if (!video || !props.modelValue) return stop()
        video.srcObject = stream
        await video.play()

        const track = stream.getVideoTracks()[0]
        const caps = (track.getCapabilities?.() ?? {}) as MediaTrackCapabilities & { torch?: boolean; focusMode?: string[] }
        torchSupported.value = Boolean(caps.torch)
        if (caps.focusMode?.includes('continuous')) {
            await track.applyConstraints({ advanced: [{ focusMode: 'continuous' } as MediaTrackConstraintSet] }).catch(() => undefined)
        }

        detector = await getDetector()
        running = true
        schedule()
    } catch (err) {
        const name = (err as DOMException)?.name
        error.value =
            name === 'NotAllowedError' || name === 'SecurityError'
                ? t('scanner.denied')
                : name === 'NotFoundError' || name === 'OverconstrainedError'
                  ? t('scanner.noCamera')
                  : t('scanner.failed')
        stop()
    } finally {
        starting.value = false
    }
}

function schedule(): void {
    timer = setTimeout(tick, 120)
}

async function tick(): Promise<void> {
    if (!running || !detector || !videoRef.value) return
    const video = videoRef.value
    if (video.readyState >= 2) {
        try {
            const found = await detector.detect(video)
            const code = found[0]?.rawValue?.trim()
            if (code) handle(code)
        } catch {
            // a bad frame; try the next one
        }
    }
    if (running) schedule()
}

function handle(code: string): void {
    const now = Date.now()
    if (code === lastCode && now - lastAt < REPEAT_MS) {
        lastAt = now
        return
    }
    lastCode = code
    lastAt = now
    beep(true)
    emit('detect', code)
}

function stop(): void {
    running = false
    clearTimeout(timer)
    stream?.getTracks().forEach((track) => track.stop())
    stream = null
    if (videoRef.value) videoRef.value.srcObject = null
}

async function toggleTorch(): Promise<void> {
    const track = stream?.getVideoTracks()[0]
    if (!track) return
    const next = !torchOn.value
    try {
        await track.applyConstraints({ advanced: [{ torch: next } as MediaTrackConstraintSet] })
        torchOn.value = next
    } catch {
        torchSupported.value = false
    }
}

function close(): void {
    emit('update:modelValue', false)
}

function onKey(e: KeyboardEvent): void {
    if (e.key === 'Escape') close()
}

watch(
    () => props.modelValue,
    (open) => {
        if (open) {
            lastCode = ''
            window.addEventListener('keydown', onKey)
            start()
        } else {
            window.removeEventListener('keydown', onKey)
            stop()
        }
    },
    { immediate: true }
)

onBeforeUnmount(() => {
    window.removeEventListener('keydown', onKey)
    clearTimeout(localTimer)
    stop()
})
</script>

<template>
    <Teleport to="body">
        <div
            v-if="modelValue"
            class="fixed inset-0 z-[3100] flex items-center justify-center bg-black/80 sm:p-6"
            role="dialog"
            aria-modal="true"
            :aria-label="t('scanner.title')"
        >
            <div class="relative flex h-full w-full flex-col overflow-hidden bg-black sm:h-[640px] sm:max-w-md sm:rounded-2xl">
                <header class="absolute inset-x-0 top-0 z-10 flex items-center justify-between gap-3 bg-gradient-to-b from-black/70 to-transparent p-4 pt-[max(1rem,env(safe-area-inset-top))] text-white">
                    <div class="min-w-0">
                        <p class="text-base font-medium">{{ t('scanner.title') }}</p>
                        <p
                            v-if="continuous"
                            class="text-xs text-white/70"
                        >
                            {{ t('scanner.continuous') }}
                        </p>
                    </div>
                    <button
                        type="button"
                        class="flex size-11 shrink-0 cursor-pointer items-center justify-center rounded-full bg-white/15 text-white hover:bg-white/25"
                        :aria-label="t('common.close')"
                        @click="close"
                    >
                        <svg class="size-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
                            <path d="M6 6l12 12M18 6 6 18" />
                        </svg>
                    </button>
                </header>

                <video
                    ref="videoRef"
                    class="h-full w-full object-cover"
                    autoplay
                    muted
                    playsinline
                />

                <!-- Viewfinder -->
                <div
                    v-if="!error"
                    class="pointer-events-none absolute inset-0 flex items-center justify-center"
                    aria-hidden="true"
                >
                    <div class="relative h-40 w-[78%] max-w-sm rounded-2xl shadow-[0_0_0_9999px_rgba(0,0,0,0.45)]">
                        <span class="absolute -top-0.5 -left-0.5 size-8 rounded-tl-2xl border-t-4 border-l-4 border-white" />
                        <span class="absolute -top-0.5 -right-0.5 size-8 rounded-tr-2xl border-t-4 border-r-4 border-white" />
                        <span class="absolute -bottom-0.5 -left-0.5 size-8 rounded-bl-2xl border-b-4 border-l-4 border-white" />
                        <span class="absolute -right-0.5 -bottom-0.5 size-8 rounded-br-2xl border-r-4 border-b-4 border-white" />
                        <span class="scan-line absolute inset-x-4 h-0.5 rounded-full bg-red-500/90" />
                    </div>
                </div>

                <div
                    v-if="starting"
                    class="absolute inset-0 flex items-center justify-center text-sm text-white/80"
                >
                    {{ t('common.loading') }}
                </div>

                <div
                    v-if="error"
                    class="absolute inset-0 flex flex-col items-center justify-center gap-4 p-8 text-center text-white"
                >
                    <svg class="size-12 text-white/60" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                        <path d="M3 3l18 18M9.5 5H15l1.5 2H19a2 2 0 0 1 2 2v8.5M17 19H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2h1M14.1 14.1A3 3 0 1 1 9.9 9.9" />
                    </svg>
                    <p class="max-w-xs text-sm leading-6">{{ error }}</p>
                    <div class="flex flex-wrap justify-center gap-2">
                        <button
                            type="button"
                            class="h-11 cursor-pointer rounded-lg bg-white px-5 text-sm font-medium text-ink disabled:opacity-60"
                            :disabled="reading"
                            @click="fileInput?.click()"
                        >
                            {{ t('scanner.fromImage') }}
                        </button>
                        <button
                            type="button"
                            class="h-11 cursor-pointer rounded-lg bg-white/15 px-5 text-sm font-medium text-white"
                            @click="close"
                        >
                            {{ t('common.close') }}
                        </button>
                    </div>
                </div>

                <footer class="absolute inset-x-0 bottom-0 z-10 flex flex-col items-center gap-3 bg-gradient-to-t from-black/75 to-transparent p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]">
                    <p
                        v-if="shownStatus"
                        :key="shownStatus.text"
                        class="max-w-full truncate rounded-full px-4 py-2 text-sm font-medium text-white"
                        :class="statusClass"
                        role="status"
                    >
                        {{ shownStatus.text }}
                    </p>
                    <p
                        v-else-if="!error"
                        class="text-center text-sm text-white/85"
                    >
                        {{ t('scanner.hint') }}
                    </p>
                    <div class="flex flex-wrap justify-center gap-2">
                        <button
                            v-if="torchSupported"
                            type="button"
                            class="flex h-11 cursor-pointer items-center gap-2 rounded-full px-5 text-sm font-medium"
                            :class="torchOn ? 'bg-white text-ink' : 'bg-white/15 text-white'"
                            @click="toggleTorch"
                        >
                            <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                                <path d="M8 2h8v5l-2 3v12h-4V10L8 7zM8 7h8" />
                            </svg>
                            {{ t('scanner.torch') }}
                        </button>
                        <button
                            v-if="!error"
                            type="button"
                            class="flex h-11 cursor-pointer items-center gap-2 rounded-full bg-white/15 px-5 text-sm font-medium text-white hover:bg-white/25 disabled:opacity-60"
                            :disabled="reading"
                            @click="fileInput?.click()"
                        >
                            <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                                <rect x="3" y="4" width="18" height="16" rx="2" />
                                <circle cx="9" cy="10" r="2" />
                                <path d="m21 16-5-5-9 9" />
                            </svg>
                            {{ reading ? t('common.loading') : t('scanner.fromImage') }}
                        </button>
                    </div>
                    <input
                        ref="fileInput"
                        type="file"
                        accept="image/*"
                        class="hidden"
                        @change="readImage"
                    >
                </footer>
            </div>
        </div>
    </Teleport>
</template>

<style scoped>
.scan-line {
    animation: scan 1.8s ease-in-out infinite;
}

@keyframes scan {
    0%,
    100% {
        top: 12%;
    }
    50% {
        top: 86%;
    }
}
</style>
