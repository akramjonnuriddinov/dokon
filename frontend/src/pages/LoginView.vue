<!-- LoginView.vue — sellers tap their name and enter a PIN; the owner uses a password -->
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { FormInstance } from 'element-plus'
import { authApi } from '../api'
import type { PinUser } from '../api/types'
import PinPad from '../components/PinPad.vue'
import { useAuthStore } from '../stores/auth'
import { errorMessage, showError } from '../utils/errors'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const pinUsers = ref<PinUser[]>([])
const loaded = ref(false)
const mode = ref<'seller' | 'owner'>('seller')
const selected = ref<PinUser | null>(null)
const pin = ref('')
const pinError = ref('')
const shake = ref(0)
const loading = ref(false)

const formRef = ref<FormInstance>()
const form = reactive({ username: '', password: '' })

const rules = computed(() => {
    void locale.value
    return {
        username: [{ required: true, message: t('login.usernameRequired'), trigger: 'blur' }],
        password: [{ required: true, message: t('login.passwordRequired'), trigger: 'blur' }],
    }
})

onMounted(async () => {
    try {
        pinUsers.value = await authApi.pinUsers()
    } catch (err) {
        showError(err)
    } finally {
        loaded.value = true
        if (pinUsers.value.length === 0) mode.value = 'owner'
    }
})

function done(): void {
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : '/'
    router.replace(redirect)
}

function choose(user: PinUser): void {
    selected.value = user
    pin.value = ''
    pinError.value = ''
}

async function submitPin(): Promise<void> {
    if (!selected.value || loading.value) return
    loading.value = true
    pinError.value = ''
    try {
        await auth.loginPin(selected.value.id, pin.value)
        done()
    } catch (err) {
        pinError.value = errorMessage(err)
        pin.value = ''
        shake.value++
    } finally {
        loading.value = false
    }
}

async function submitOwner(): Promise<void> {
    if (!(await formRef.value?.validate().catch(() => false))) return
    loading.value = true
    try {
        await auth.loginOwner(form.username.trim(), form.password)
        done()
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}
</script>

<template>
    <div
        v-loading="!loaded"
        class="w-full max-w-md rounded-2xl border border-line bg-white p-6 sm:p-10"
    >
        <!-- Seller: pick a name, then the PIN -->
        <template v-if="mode === 'seller'">
            <template v-if="!selected">
                <h1 class="text-2xl font-medium tracking-tight text-ink">{{ t('login.title') }}</h1>
                <p class="mt-2 text-sm text-muted">{{ t('login.chooseSeller') }}</p>
                <div class="mt-6 grid grid-cols-2 gap-3">
                    <button
                        v-for="user in pinUsers"
                        :key="user.id"
                        type="button"
                        class="flex h-24 cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border border-line text-ink transition-colors hover:border-brand hover:bg-brand-soft"
                        @click="choose(user)"
                    >
                        <span class="flex size-10 items-center justify-center rounded-full bg-brand text-lg font-semibold text-white uppercase">
                            {{ user.name.slice(0, 1) }}
                        </span>
                        <span class="max-w-full truncate px-2 text-base font-medium">{{ user.name }}</span>
                    </button>
                </div>
            </template>

            <template v-else>
                <button
                    type="button"
                    class="inline-flex cursor-pointer items-center gap-1 text-sm text-muted hover:text-brand"
                    @click="selected = null"
                >
                    <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                        <path d="M15 18l-6-6 6-6" />
                    </svg>
                    {{ t('login.otherUser') }}
                </button>
                <h1 class="mt-4 text-center text-xl font-medium text-ink">{{ t('login.pinFor', { name: selected.name }) }}</h1>
                <p
                    class="mt-2 min-h-5 text-center text-sm text-debt"
                    role="alert"
                >
                    {{ pinError }}
                </p>
                <div class="mt-4">
                    <PinPad
                        v-model="pin"
                        :disabled="loading"
                        :shake="shake"
                        @submit="submitPin"
                    />
                </div>
            </template>

            <button
                type="button"
                class="mt-8 w-full cursor-pointer text-center text-sm text-brand hover:underline"
                @click="mode = 'owner'"
            >
                {{ t('login.ownerLink') }}
            </button>
        </template>

        <!-- Owner: username and password -->
        <template v-else>
            <h1 class="text-2xl font-medium tracking-tight text-ink">{{ t('login.ownerTitle') }}</h1>
            <p class="mt-2 text-sm text-muted">{{ t('login.ownerText') }}</p>
            <el-form
                ref="formRef"
                :model="form"
                :rules="rules"
                label-position="top"
                class="mt-8"
                @submit.prevent="submitOwner"
            >
                <el-form-item
                    :label="t('login.username')"
                    prop="username"
                >
                    <el-input
                        v-model="form.username"
                        autocomplete="username"
                        autocapitalize="off"
                        autofocus
                    />
                </el-form-item>
                <el-form-item
                    :label="t('login.password')"
                    prop="password"
                >
                    <el-input
                        v-model="form.password"
                        type="password"
                        autocomplete="current-password"
                        show-password
                    />
                </el-form-item>
                <el-button
                    type="primary"
                    native-type="submit"
                    :loading="loading"
                    class="mt-2! h-12! w-full! rounded-lg! text-base! font-medium!"
                >
                    {{ t('login.submit') }}
                </el-button>
            </el-form>
            <button
                v-if="pinUsers.length"
                type="button"
                class="mt-6 w-full cursor-pointer text-center text-sm text-brand hover:underline"
                @click="mode = 'seller'"
            >
                {{ t('login.sellerLink') }}
            </button>
        </template>
    </div>
</template>
