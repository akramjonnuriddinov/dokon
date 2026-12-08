import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import basicSsl from '@vitejs/plugin-basic-ssl'
import { defineConfig } from 'vite'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

const apiTarget = process.env.VITE_PROXY_TARGET ?? 'http://localhost:9098'
// VITE_HTTPS=1 pnpm dev --host: test camera scanning from a phone on the same Wi-Fi
// (phone browsers only allow the camera over https).
const https = process.env.VITE_HTTPS === '1'

export default defineConfig({
    plugins: [
        vue(),
        tailwindcss(),
        AutoImport({
            resolvers: [ElementPlusResolver()],
        }),
        Components({
            resolvers: [ElementPlusResolver()],
        }),
        ...(https ? [basicSsl()] : []),
    ],
    css: {
        preprocessorOptions: {
            scss: { api: 'modern-compiler' },
        },
    },
    // Pre-bundle Element Plus component styles so dev doesn't reload on first visit to each page
    optimizeDeps: {
        include: [
            'element-plus/es',
            'element-plus/es/components/*/style/css',
            '@element-plus/icons-vue',
            'vue-i18n',
        ],
    },
    server: {
        port: 5174,
        proxy: {
            '/api': apiTarget,
        },
    },
})
