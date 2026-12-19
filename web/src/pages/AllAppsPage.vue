<template>
  <div class="space-y-5">
    <!-- 顶部检索、排序与编辑控制栏 -->
    <section class="fluent-acrylic rounded-2xl p-3.5 sm:p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5 flex-1 min-w-[220px]">
        <div class="relative flex-1 max-w-md">
          <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('allApps.searchPlaceholder')"
            class="ui-input ui-input-sm !pl-8"
          />
        </div>

        <select v-model="sortBy" class="ui-select !py-1.5 !text-xs !w-auto">
          <option value="created_desc">{{ t('allApps.sortCreatedDesc') }}</option>
          <option value="created_asc">{{ t('allApps.sortCreatedAsc') }}</option>
          <option value="name_asc">{{ t('allApps.sortNameAsc') }}</option>
          <option value="name_desc">{{ t('allApps.sortNameDesc') }}</option>
        </select>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          :class="editMode ? 'btn-primary btn-sm' : 'btn-secondary btn-sm'"
          @click="toggleEditMode"
        >
          <Check v-if="editMode" class="w-3.5 h-3.5" />
          <Pencil v-else class="w-3.5 h-3.5" />
          <span>{{ editMode ? t('allApps.doneEdit') : t('allApps.editMode') }}</span>
        </button>

        <button type="button" class="btn-soft btn-sm" @click="openCreateModal">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('allApps.newApp') }}</span>
        </button>
      </div>
    </section>

    <!-- 编辑模式批量删除工具栏 -->
    <section
      v-if="editMode && selectedDeletableCount > 0"
      class="rounded-2xl bg-rose-500/10 border border-rose-400/25 px-4 py-2.5 flex flex-wrap items-center justify-between gap-3"
    >
      <span class="text-xs font-medium text-rose-200">
        {{ t('allApps.selectedCount', { count: selectedDeletableCount }) }}
      </span>
      <div class="flex items-center gap-2">
        <button type="button" :disabled="batchBusy" class="btn-danger btn-xs" @click="runBatchDelete">
          <Trash2 class="w-3.5 h-3.5" />
          <span>{{ t('allApps.batchDelete') }}</span>
        </button>
        <button type="button" class="btn-ghost btn-xs" @click="clearSelection">
          {{ t('common.cancel') }}
        </button>
      </div>
    </section>

    <!-- macOS Launchpad 风格应用网格 -->
    <section v-if="filteredApps.length === 0" class="fluent-acrylic rounded-2xl py-16 text-center text-sm text-zinc-500">
      {{ t('allApps.empty') }}
    </section>

    <section
      v-else
      class="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-5 lg:grid-cols-6 gap-x-4 gap-y-6 sm:gap-x-6 sm:gap-y-7 py-2 px-1"
    >
      <div
        v-for="app in filteredApps"
        :key="app.id"
        class="group relative flex flex-col items-center text-center gap-2.5 p-3 rounded-2xl transition-all duration-150 select-none cursor-pointer"
        :class="[
          editMode && selectedIds.has(app.id)
            ? 'bg-sky-500/15 ring-1 ring-sky-400/50'
            : 'hover:bg-white/[0.06]',
        ]"
        @click="handleTileClick(app)"
      >
        <!-- 编辑模式左上角：自定义应用多选框 / 系统核心应用保护盾 -->
        <div
          v-if="editMode"
          class="absolute top-1.5 left-1.5 z-10"
          @click.stop
        >
          <input
            v-if="!app.is_system"
            type="checkbox"
            :checked="selectedIds.has(app.id)"
            class="rounded accent-sky-400 w-3.5 h-3.5 cursor-pointer"
            @change="toggleSelect(app.id)"
          />
          <span
            v-else
            :title="t('allApps.coreProtectedHint')"
            class="inline-flex items-center justify-center w-5 h-5 rounded-full bg-white/8 text-zinc-400"
          >
            <Shield class="w-3 h-3" />
          </span>
        </div>

        <!-- 编辑模式右上角：编辑 & 删除 -->
        <div
          v-if="editMode"
          class="absolute top-1.5 right-1.5 z-10 flex items-center gap-1"
          @click.stop
        >
          <button
            type="button"
            :title="t('common.edit')"
            class="keep-light-text w-6 h-6 rounded-full bg-black/65 hover:bg-blue-600 text-zinc-100 hover:text-white flex items-center justify-center shadow-md transition-colors"
            @click="openEditModal(app)"
          >
            <Pencil class="w-3 h-3" />
          </button>
          <button
            v-if="!app.is_system"
            type="button"
            :title="t('common.delete')"
            class="keep-light-text w-6 h-6 rounded-full bg-rose-600/90 hover:bg-rose-500 text-white flex items-center justify-center shadow-md transition-colors"
            @click="deleteSingleApp(app)"
          >
            <X class="w-3 h-3" />
          </button>
        </div>

        <!-- 大尺寸应用图标 -->
        <AppIcon
          :icon="app.icon"
          :accent="app.accent"
          size="lg"
          class="group-hover:scale-105 transition-transform duration-200"
        />

        <!-- 应用名称 -->
        <span class="text-xs sm:text-sm font-medium text-zinc-100 leading-snug line-clamp-2 w-full">
          {{ localizeAppTitle(app) }}
        </span>
      </div>
    </section>

    <AppFormModal
      :open="modalOpen"
      :editing-app="editingApp"
      @close="modalOpen = false"
      @save="saveApp"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Check, Pencil, Plus, Search, Shield, Trash2, X } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const toast = useToastStore()

const searchQuery = ref('')
const sortBy = ref<'created_desc' | 'created_asc' | 'name_asc' | 'name_desc'>('created_desc')
const editMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())
const batchBusy = ref(false)

const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)

const filteredApps = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const base = q
    ? portal.apps.filter((a) => {
        const title = localizeAppTitle(a).toLowerCase()
        const sub = localizeAppSubtitle(a).toLowerCase()
        const cat = localizeCategory(a.category).toLowerCase()
        return (
          title.includes(q) ||
          sub.includes(q) ||
          a.url.toLowerCase().includes(q) ||
          cat.includes(q)
        )
      })
    : [...portal.apps]

  base.sort((a, b) => {
    if (sortBy.value === 'name_asc') {
      return localizeAppTitle(a).localeCompare(localizeAppTitle(b))
    }
    if (sortBy.value === 'name_desc') {
      return localizeAppTitle(b).localeCompare(localizeAppTitle(a))
    }
    const ta = new Date(a.created_at).getTime() || a.id
    const tb = new Date(b.created_at).getTime() || b.id
    if (sortBy.value === 'created_asc') {
      return ta - tb || a.id - b.id
    }
    return tb - ta || b.id - a.id
  })
  return base
})

const selectedDeletableCount = computed(() => {
  let count = 0
  for (const a of portal.apps) {
    if (selectedIds.value.has(a.id) && !a.is_system) count++
  }
  return count
})

function toggleEditMode() {
  editMode.value = !editMode.value
  if (!editMode.value) {
    clearSelection()
  }
}

function toggleSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

function clearSelection() {
  selectedIds.value = new Set()
}

function handleTileClick(app: PortalApp) {
  if (editMode.value) {
    if (!app.is_system) {
      toggleSelect(app.id)
    } else {
      openEditModal(app)
    }
    return
  }
  portal.launchApp(app, router)
}

function openCreateModal() {
  editingApp.value = null
  modalOpen.value = true
}

function openEditModal(app: PortalApp) {
  editingApp.value = app
  modalOpen.value = true
}

async function saveApp(payload: PortalAppInput) {
  try {
    if (editingApp.value) {
      await portal.updateApp(editingApp.value.id, payload)
      toast.success(t('home.shortcutUpdated'))
    } else {
      await portal.createApp(payload)
      toast.success(t('home.shortcutAdded'))
    }
    modalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function deleteSingleApp(app: PortalApp) {
  if (app.is_system) {
    toast.info(t('allApps.coreProtectedHint'))
    return
  }
  if (!window.confirm(t('home.confirmRemove', { title: localizeAppTitle(app) }))) return
  try {
    await portal.deleteApp(app.id)
    const next = new Set(selectedIds.value)
    next.delete(app.id)
    selectedIds.value = next
    toast.success(t('home.shortcutRemoved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

async function runBatchDelete() {
  const ids = Array.from(selectedIds.value)
  if (ids.length === 0 || selectedDeletableCount.value === 0) return
  if (!window.confirm(t('allApps.confirmBatchDelete', { count: selectedDeletableCount.value }))) {
    return
  }
  batchBusy.value = true
  try {
    const affected = await portal.batchAppsAction('delete', ids)
    toast.success(t('allApps.batchDone', { count: affected }))
    clearSelection()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  } finally {
    batchBusy.value = false
  }
}
</script>
