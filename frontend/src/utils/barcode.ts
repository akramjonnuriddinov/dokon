// Camera barcode reading. Uses the browser's own BarcodeDetector where it exists
// (Chrome on Android) and otherwise a WebAssembly reader served from our own
// server, so scanning works without internet and on iPhones too.

export interface Detector {
    detect(source: HTMLVideoElement | ImageBitmap): Promise<{ rawValue: string }[]>
}

// Retail codes first; code_128/39 and ITF cover wholesale boxes, QR covers home-made labels.
const FORMATS = ['ean_13', 'ean_8', 'upc_a', 'upc_e', 'code_128', 'code_39', 'itf', 'qr_code'] as const

interface NativeDetectorClass {
    new (options: { formats: string[] }): Detector
    getSupportedFormats(): Promise<string[]>
}

let detectorPromise: Promise<Detector> | null = null

async function create(): Promise<Detector> {
    const Native = (window as unknown as { BarcodeDetector?: NativeDetectorClass }).BarcodeDetector
    if (Native) {
        try {
            const supported = await Native.getSupportedFormats()
            if (supported.includes('ean_13')) {
                return new Native({ formats: FORMATS.filter((f) => supported.includes(f)) })
            }
        } catch {
            // fall back to the WebAssembly reader
        }
    }
    const [{ BarcodeDetector, prepareZXingModule }, { default: wasmUrl }] = await Promise.all([
        import('barcode-detector/ponyfill'),
        import('zxing-wasm/reader/zxing_reader.wasm?url'),
    ])
    prepareZXingModule({
        overrides: {
            locateFile: (path: string, prefix: string) => (path.endsWith('.wasm') ? wasmUrl : prefix + path),
        },
        fireImmediately: true,
    })
    return new BarcodeDetector({ formats: [...FORMATS] }) as unknown as Detector
}

/** One shared detector; the WebAssembly module loads on first use. */
export function getDetector(): Promise<Detector> {
    detectorPromise ??= create().catch((err) => {
        detectorPromise = null
        throw err
    })
    return detectorPromise
}

/** getUserMedia only exists on https:// or localhost. */
export function cameraAvailable(): boolean {
    return Boolean(navigator.mediaDevices?.getUserMedia)
}

export function cameraBlockedByHttp(): boolean {
    return !window.isSecureContext
}

let audio: AudioContext | null = null

/** Short shop-scanner beep and a buzz, so the seller knows it read. */
export function beep(ok = true): void {
    try {
        audio ??= new AudioContext()
        const osc = audio.createOscillator()
        const gain = audio.createGain()
        osc.frequency.value = ok ? 1650 : 300
        gain.gain.value = 0.08
        osc.connect(gain).connect(audio.destination)
        osc.start()
        osc.stop(audio.currentTime + (ok ? 0.09 : 0.25))
    } catch {
        // no audio
    }
    navigator.vibrate?.(ok ? 60 : [80, 60, 80])
}
