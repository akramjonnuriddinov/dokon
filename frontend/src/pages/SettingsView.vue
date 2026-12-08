<!-- SettingsView.vue — shop details, sellers and their PINs, the owner's password -->
<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { authApi, settingsApi, usersApi } from '../api'
import type { User } from '../api/types'
import AppCard from '../components/AppCard.vue'
import { useAuthStore } from '../stores/auth'
import { useShopStore } from '../stores/shop'
import { applyDocumentTitle } from '../router'
import { errorCode, showError } from '../utils/errors'

const { t, locale } = useI18n()
const auth = useAuthStore()
const shop = useShopStore()

const shopForm = reactive({ shop_name: '', shop_phone: '', shop_address: '' })
const savingShop = ref(false)

const users = ref<User[]>([])
const sellers = computed(() => users.value.filter((u) => u.role === 'seller'))
const sellerOpen = ref(false)
const sellerForm = reactive({ name: '', pin: '' })
const savingSeller = ref(false)

const passwordRef = ref<FormInstance>()
const passwords = reactive({ current: '', next: '', confirm: '' })
const changingPassword = ref(false)

const pinValid = (pin: string) => /^\d{4,6}$/.test(pin)

const passwordRules = computed(() => {
    void locale.value
    return {
        current: [{ required: true, message: t('login.passwordRequired'), trigger: 'blur' }],
        next: [
            { required: true, message: t('login.passwordRequired'), trigger: 'blur' },
            { min: 6, max: 72, message: t('settings.passwordLength'), trigger: 'blur' },
        ],
        confirm: [
            {
                validator: (_r: unknown, value: string, cb: (e?: Error) => void) =>
                    value !== passwords.next ? cb(new Error(t('settings.passwordMismatch'))) : cb(),
                trigger: 'blur',
            },
        ],
    }
})

async function loadUsers(): Promise<void> {
    users.value = await usersApi.list().catch(() => [])
}

onMounted(async () => {
    loadUsers()
    try {
        const s = await settingsApi.get()
        shopForm.shop_name = s.shop_name ?? ''
        shopForm.shop_phone = s.shop_phone ?? ''
        shopForm.shop_address = s.shop_address ?? ''
    } catch (err) {
        showError(err)
    }
})

async function saveShop(): Promise<void> {
    savingShop.value = true
    try {
        shop.setSettings(await settingsApi.save({ ...shopForm }))
        applyDocumentTitle()
        ElMessage.success(t('common.saved'))
    } catch (err) {
        showError(err)
    } finally {
        savingShop.value = false
    }
}

function openSeller(): void {
    sellerForm.name = ''
    sellerForm.pin = ''
    sellerOpen.value = true
}

async function addSeller(): Promise<void> {
    if (!sellerForm.name.trim() || !pinValid(sellerForm.pin)) return
    savingSeller.value = true
    try {
        await usersApi.createSeller(sellerForm.name.trim(), sellerForm.pin)
        sellerOpen.value = false
        await loadUsers()
    } catch (err) {
        showError(err)
    } finally {
        savingSeller.value = false
    }
}

async function resetPin(u: User): Promise<void> {
    let pin: string
    try {
        const res = await ElMessageBox.prompt(t('settings.pinHint'), t('settings.newPinFor', { name: u.name }), {
            confirmButtonText: t('common.save'),
            cancelButtonText: t('common.cancel'),
            inputType: 'password',
            inputValidator: (v: string) => pinValid(v ?? '') || t('settings.pinInvalid'),
        })
        pin = res.value
    } catch {
        return
    }
    try {
        await usersApi.setPin(u.id, pin)
        ElMessage.success(t('settings.pinChanged'))
    } catch (err) {
        showError(err)
    }
}

async function rename(u: User): Promise<void> {
    let name: string
    try {
        const res = await ElMessageBox.prompt('', t('common.edit'), {
            confirmButtonText: t('common.save'),
            cancelButtonText: t('common.cancel'),
            inputValue: u.name,
            inputValidator: (v: string) => (v?.trim().length ?? 0) > 0 || t('errors.field', { field: t('settings.sellerName') }),
        })
        name = res.value.trim()
    } catch {
        return
    }
    try {
        await usersApi.update(u.id, name, u.is_active)
        await loadUsers()
        if (u.id === auth.user?.id) auth.refreshMe()
    } catch (err) {
        showError(err)
    }
}

async function toggle(u: User): Promise<void> {
    try {
        await usersApi.update(u.id, u.name, !u.is_active)
        await loadUsers()
    } catch (err) {
        showError(err)
    }
}

async function changePassword(): Promise<void> {
    if (!(await passwordRef.value?.validate().catch(() => false))) return
    changingPassword.value = true
    try {
        await authApi.changePassword(passwords.current, passwords.next)
        ElMessage.success(t('settings.passwordChanged'))
        passwords.current = passwords.next = passwords.confirm = ''
        passwordRef.value?.resetFields()
    } catch (err) {
        if (errorCode(err) === 'validation') ElMessage.error(t('settings.passwordWrong'))
        else showError(err)
    } finally {
        changingPassword.value = false
    }
}
</script>

<template>
    <div class="grid gap-6 xl:grid-cols-[1fr_400px]">
        <div class="space-y-6">
            <AppCard :title="t('settings.shop')">
                <el-form
                    label-position="top"
                    @submit.prevent="saveShop"
                >
                    <el-form-item :label="t('settings.shopName')">
                        <el-input
                            v-model="shopForm.shop_name"
                            maxlength="80"
                        />
                    </el-form-item>
                    <div class="grid gap-x-4 sm:grid-cols-2">
                        <el-form-item :label="t('settings.shopPhone')">
                            <el-input
                                v-model="shopForm.shop_phone"
                                maxlength="30"
                                placeholder="+998 90 123 45 67"
                            />
                        </el-form-item>
                        <el-form-item :label="t('settings.shopAddress')">
                            <el-input
                                v-model="shopForm.shop_address"
                                maxlength="200"
                            />
                        </el-form-item>
                    </div>
                    <el-button
                        type="primary"
                        native-type="submit"
                        :loading="savingShop"
                    >
                        {{ t('common.save') }}
                    </el-button>
                </el-form>
            </AppCard>

            <AppCard
                :title="t('settings.sellers')"
                :padded="false"
            >
                <template #actions>
                    <el-button
                        type="primary"
                        :icon="Plus"
                        @click="openSeller"
                    >
                        {{ t('settings.addSeller') }}
                    </el-button>
                </template>
                <p class="border-b border-line px-5 py-3 text-sm text-muted">{{ t('settings.sellersText') }}</p>
                <el-empty
                    v-if="sellers.length === 0"
                    :description="t('settings.noSellers')"
                />
                <ul class="divide-y divide-line">
                    <li
                        v-for="u in sellers"
                        :key="u.id"
                        class="flex flex-wrap items-center gap-3 px-4 py-3 sm:px-5"
                    >
                        <span
                            class="flex size-9 shrink-0 items-center justify-center rounded-full text-sm font-semibold uppercase"
                            :class="u.is_active ? 'bg-brand text-white' : 'bg-surface text-muted'"
                        >{{ u.name.slice(0, 1) }}</span>
                        <span class="min-w-0 flex-1">
                            <span
                                class="block truncate font-medium"
                                :class="u.is_active ? 'text-ink' : 'text-muted line-through'"
                            >{{ u.name }}</span>
                            <span class="text-xs text-muted">{{ u.is_active ? t('settings.active') : t('settings.disabled') }}</span>
                        </span>
                        <div class="flex gap-2">
                            <el-button
                                size="small"
                                @click="rename(u)"
                            >
                                {{ t('common.edit') }}
                            </el-button>
                            <el-button
                                size="small"
                                @click="resetPin(u)"
                            >
                                {{ t('settings.resetPin') }}
                            </el-button>
                            <el-button
                                size="small"
                                :type="u.is_active ? 'danger' : 'success'"
                                plain
                                @click="toggle(u)"
                            >
                                {{ u.is_active ? t('settings.disable') : t('settings.enable') }}
                            </el-button>
                        </div>
                    </li>
                </ul>
            </AppCard>
        </div>

        <div class="space-y-6">
            <AppCard :title="t('settings.account')">
                <div class="flex items-center gap-3">
                    <span class="flex size-10 items-center justify-center rounded-full bg-brand text-base font-semibold text-white uppercase">
                        {{ (auth.user?.name ?? '?').slice(0, 1) }}
                    </span>
                    <span class="min-w-0 flex-1">
                        <span class="block truncate font-medium text-ink">{{ auth.user?.name }}</span>
                        <span class="text-xs text-muted">{{ t('roles.owner') }} · {{ auth.user?.username }}</span>
                    </span>
                    <el-button
                        v-if="auth.user"
                        size="small"
                        @click="rename(auth.user)"
                    >
                        {{ t('common.edit') }}
                    </el-button>
                </div>
            </AppCard>

            <AppCard :title="t('settings.password')">
                <el-form
                    ref="passwordRef"
                    :model="passwords"
                    :rules="passwordRules"
                    label-position="top"
                    @submit.prevent="changePassword"
                >
                    <el-form-item
                        :label="t('settings.currentPassword')"
                        prop="current"
                    >
                        <el-input
                            v-model="passwords.current"
                            type="password"
                            autocomplete="current-password"
                            show-password
                        />
                    </el-form-item>
                    <el-form-item
                        :label="t('settings.newPassword')"
                        prop="next"
                    >
                        <el-input
                            v-model="passwords.next"
                            type="password"
                            autocomplete="new-password"
                            show-password
                        />
                    </el-form-item>
                    <el-form-item
                        :label="t('settings.confirmPassword')"
                        prop="confirm"
                    >
                        <el-input
                            v-model="passwords.confirm"
                            type="password"
                            autocomplete="new-password"
                            show-password
                        />
                    </el-form-item>
                    <el-button
                        type="primary"
                        native-type="submit"
                        :loading="changingPassword"
                    >
                        {{ t('settings.password') }}
                    </el-button>
                </el-form>
            </AppCard>
        </div>

        <el-dialog
            v-model="sellerOpen"
            :title="t('settings.addSeller')"
            width="min(420px, 94vw)"
            align-center
        >
            <el-form
                label-position="top"
                @submit.prevent="addSeller"
            >
                <el-form-item :label="t('settings.sellerName')">
                    <el-input
                        v-model="sellerForm.name"
                        maxlength="60"
                        autofocus
                    />
                </el-form-item>
                <el-form-item
                    :label="t('settings.pin')"
                    :error="sellerForm.pin && !pinValid(sellerForm.pin) ? t('settings.pinInvalid') : ''"
                >
                    <el-input
                        v-model="sellerForm.pin"
                        inputmode="numeric"
                        maxlength="6"
                        autocomplete="off"
                        :placeholder="t('settings.pinHint')"
                    />
                </el-form-item>
                <button
                    type="submit"
                    class="hidden"
                />
            </el-form>
            <template #footer>
                <el-button @click="sellerOpen = false">{{ t('common.cancel') }}</el-button>
                <el-button
                    type="primary"
                    :loading="savingSeller"
                    :disabled="!sellerForm.name.trim() || !pinValid(sellerForm.pin)"
                    @click="addSeller"
                >
                    {{ t('common.add') }}
                </el-button>
            </template>
        </el-dialog>
    </div>
</template>
