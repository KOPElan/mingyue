<template>
  <div class="space-y-4 sm:space-y-5">
    <!-- 顶部检索、排序与添加工具栏 -->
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
        <label class="inline-flex items-center gap-2 px-3 py-1.5 rounded-xl bg-white/6 text-xs text-zinc-300 cursor-pointer select-none">
          <input
            type="checkbox"
            :checked="allVisibleSelected"
            :indeterminate="someVisibleSelected && !allVisibleSelected"
            class="rounded accent-sky-400 w-3.5 h-3.5 cursor-pointer"
            @change="toggleSelectAll"
          />
          <span>{{ t('allApps.selectAll') }}</span>
        </label>

        <button type="button" class="btn-primary btn-sm" @click="openCreateModal">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('allApps.addApp') }}</span>
        </button>
      </div>
    </section>

    <!-- 多选批量操作栏 -->
    <section
      v-if="selectedIds.size > 0"
      class="rounded-2xl bg-sky-500/12 border border-sky-400/25 px-4 py-3 flex flex-wrap items-center justify-between gap-3"
    >
      <div class="flex items-center gap-2.5 text-xs">
        <span class="keep-light-text px-2.5 py-0.5 rounded-full bg-blue-600 text-white font-semibold">
          {{ t('allApps.selectedCount', { count: selectedIds.size }) }}
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button type="button" :disabled="batchBusy" class="btn-soft btn-xs" @click="runBatch('add_home')">
          <Home class="w-3.5 h-3.5" />
          <span>{{ t('allApps.batchAddHome') }}</span>
        </button>
        <button type="button" :disabled="batchBusy" class="btn-secondary btn-xs" @click="runBatch('remove_home')">
          <span>{{ t('allApps.batchRemoveHome') }}</span>
        </button>
        <button type="button" :disabled="batchBusy" class="btn-soft btn-xs" @click="runBatch('add_dock')">
          <Pin class="w-3.5 h-3.5" />
          <span>{{ t('allApps.batchAddDock') }}</span>
        </button>
        <button type="button" :disabled="batchBusy" class="btn-secondary btn-xs" @click="runBatch('remove_dock')">
          <span>{{ t('allApps.batchRemoveDock') }}</span>
        </button>
        <button
          type="button"
          :disabled="batchBusy || selectedDeletableCount === 0"
          :title="selectedDeletableCount === 0 ? t('allApps.coreProtectedHint') : ''"
          class="btn-danger btn-xs"
          @click="runBatch('delete')"
        >
          <Trash2 class="w-3.5 h-3.5" />
          <span>{{ t('allApps.batchDelete') }}</span>
        </button>
        <button type="button" class="btn-ghost btn-xs" @click="clearSelection">
          {{ t('common.cancel') }}
        </button>
      </div>
    </section>

    <!-- 全部应用列表网格 -->
    <section v-if="filteredApps.length === 0" class="fluent-acrylic rounded-2xl py-14 text-center text-sm text-zinc-500">
      {{ t('allApps.empty') }}
    </section>

    <section v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      <div
        v-for="app in filteredApps"
        :key="app.id"
        class="fluent-card rounded-2xl p-3.5 flex items-start gap-3 transition-all cursor-pointer"
        :class="selectedIds.has(app.id) ? 'ring-2 ring-sky-400/60 bg-sky-500/8' : 'hover:border-white/15'"
        @click="launchFromAllApps(app)"
      >
        <div class="pt-1 shrink-0" @click.stop>
          <input
            type="checkbox"
            :checked="selectedIds.has(app.id)"
            class="rounded accent-sky-400 w-4 h-4 cursor-pointer"
            @change="toggleSelect(app.id)"
          />
        </div>

        <AppIcon :icon="app.icon" :accent="app.accent" size="md" class="shrink-0" />

        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-semibold text-white truncate">{{ localizeAppTitle(app) }}</span>
            <div class="flex items-center gap-1 shrink-0" @click.stop>
              <button
                type="button"
                :title="t('common.edit')"
                class="btn-ghost btn-icon-sm"
                @click="openEditModal(app)"
              >
                <Pencil class="w-3.5 h-3.5" />
              </button>
              <button
                v-if="!app.is_system"
                type="button"
                :title="t('common.delete')"
                class="btn-ghost btn-icon-sm hover:!bg-rose-500/20 hover:!text-rose-400"
                @click="deleteSingleApp(app)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
              <span
                v-else
                :title="t('allApps.coreProtectedHint')"
                class="p-1.5 text-zinc-500"
              >
                <Shield class="w-3.5 h-3.5" />
              </span>
            </div>
          </div>

          <p class="text-xs text-zinc-400 truncate">{{ localizeAppSubtitle(app) }}</p>

          <div class="flex flex-wrap items-center gap-1.5 pt-1">
            <span
              v-if="app.is_system"
              class="px-2 py-0.5 rounded-full text-[10px] bg-sky-500/15 text-sky-300 ring-1 ring-sky-400/25"
            >
              {{ t('allApps.coreBadge') }}
            </span>
            <span
              v-if="app.is_home"
              class="px-2 py-0.5 rounded-full text-[10px] bg-emerald-500/15 text-emerald-300"
            >
              {{ t('allApps.onHomeBadge') }}
            </span>
            <span
              v-if="app.is_dock"
              class="px-2 py-0.5 rounded-full text-[10px] bg-indigo-500/15 text-indigo-300"
            >
              {{ t('allApps.onDockBadge') }}
            </span>
            <span class="px-2 py-0.5 rounded-full text-[10px] bg-white/6 text-zinc-400">
              {{ localizeCategory(app.category) }}
            </span>
          </div>
        </div>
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
import { Home, Pencil, Pin, Plus, Search, Shield, Trash2 } from 'lucide-vue-next'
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

const allVisibleSelected = computed(
  () => filteredApps.value.length > 0 && filteredApps.value.every((a) => selectedIds.value.has(a.id)),
)
const someVisibleSelected = computed(() => filteredApps.value.some((a) => selectedIds.value.has(a.id)))

const selectedDeletableCount = computed(() => {
  let count = 0
  for (const a of portal.apps) {
    if (selectedIds.value.has(a.id) && !a.is_system) count++
  }
  return count
})

function toggleSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

function toggleSelectAll() {
  if (allVisibleSelected.value) {
    selectedIds.value = new Set()
  } else {
    selectedIds.value = new Set(filteredApps.value.map((a) => a.id))
  }
}

function clearSelection() {
  selectedIds.value = new Set()
}

function launchFromAllApps(app: PortalApp) {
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

async function runBatch(action: 'add_home' | 'remove_home' | 'add_dock' | 'remove_dock' | 'delete') {
  const ids = Array.from(selectedIds.value)
  if (ids.length === 0) return

  if (action === 'delete') {
    if (selectedDeletableCount.value === 0) {
      toast.info(t('allApps.noDeletable'))
      return
    }
    if (!window.confirm(t('allApps.confirmBatchDelete', { count: selectedDeletableCount.value }))) {
      return
    }
  }

  batchBusy.value = true
  try {
    const affected = await portal.batchAppsAction(action, ids)
    toast.success(t('allApps.batchDone', { count: affected }))
    clearSelection()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  } finally {
    batchBusy.value = false
  }
}
</script>
