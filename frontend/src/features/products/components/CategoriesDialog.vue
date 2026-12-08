<!-- CategoriesDialog.vue — add, rename and delete categories in place -->
<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { categoriesApi } from '../../../api'
import type { Category } from '../../../api/types'
import { showError } from '../../../utils/errors'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; changed: [] }>()

const { t } = useI18n()
const list = ref<Category[]>([])
const name = ref('')
const editing = ref<number | null>(null)
const editName = ref('')
const loading = ref(false)

async function load(): Promise<void> {
    loading.value = true
    try {
        list.value = await categoriesApi.list()
    } catch (err) {
        showError(err)
    } finally {
        loading.value = false
    }
}

watch(
    () => props.modelValue,
    (open) => {
        if (open) load()
    }
)

async function add(): Promise<void> {
    if (!name.value.trim()) return
    try {
        await categoriesApi.create(name.value.trim())
        name.value = ''
        await load()
        emit('changed')
    } catch (err) {
        showError(err)
    }
}

function startEdit(c: Category): void {
    editing.value = c.id
    editName.value = c.name
}

async function rename(c: Category): Promise<void> {
    if (!editName.value.trim() || editName.value.trim() === c.name) {
        editing.value = null
        return
    }
    try {
        await categoriesApi.rename(c.id, editName.value.trim())
        editing.value = null
        await load()
        emit('changed')
    } catch (err) {
        showError(err)
    }
}

async function remove(c: Category): Promise<void> {
    try {
        await ElMessageBox.confirm(t('categories.deleteConfirm', { name: c.name }), t('common.confirm'), {
            type: 'warning',
            confirmButtonText: t('common.delete'),
            cancelButtonText: t('common.cancel'),
            confirmButtonClass: 'el-button--danger',
        })
    } catch {
        return
    }
    try {
        await categoriesApi.remove(c.id)
        await load()
        emit('changed')
    } catch (err) {
        showError(err)
    }
}
</script>

<template>
    <el-dialog
        :model-value="modelValue"
        :title="t('categories.title')"
        width="min(480px, 94vw)"
        align-center
        @update:model-value="emit('update:modelValue', $event)"
    >
        <form
            class="flex gap-2"
            @submit.prevent="add"
        >
            <el-input
                v-model="name"
                :placeholder="t('categories.placeholder')"
                maxlength="80"
            />
            <el-button
                type="primary"
                native-type="submit"
                :icon="Plus"
            >
                {{ t('common.add') }}
            </el-button>
        </form>

        <div
            v-loading="loading"
            class="mt-4 max-h-[50vh] overflow-y-auto"
        >
            <el-empty
                v-if="!loading && list.length === 0"
                :description="t('categories.empty')"
            />
            <ul class="divide-y divide-line">
                <li
                    v-for="c in list"
                    :key="c.id"
                    class="flex items-center gap-2 py-2"
                >
                    <template v-if="editing === c.id">
                        <el-input
                            v-model="editName"
                            maxlength="80"
                            autofocus
                            @keydown.enter.prevent="rename(c)"
                        />
                        <el-button
                            type="primary"
                            @click="rename(c)"
                        >
                            {{ t('common.save') }}
                        </el-button>
                    </template>
                    <template v-else>
                        <span class="min-w-0 flex-1">
                            <span class="block truncate text-ink">{{ c.name }}</span>
                            <span class="text-xs text-muted">{{ t('categories.count', { n: c.products_count }) }}</span>
                        </span>
                        <el-button
                            size="small"
                            @click="startEdit(c)"
                        >
                            {{ t('common.edit') }}
                        </el-button>
                        <el-button
                            size="small"
                            type="danger"
                            plain
                            @click="remove(c)"
                        >
                            {{ t('common.delete') }}
                        </el-button>
                    </template>
                </li>
            </ul>
        </div>
    </el-dialog>
</template>
