<template>
  <div class="lp-root flex flex-col min-h-[420px] select-none" :class="{ 'is-editing': editMode }">
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderPortal position="center">
      <SearchInput
        v-model="searchQuery"
        variant="glass"
        :placeholder="t('allApps.searchPlaceholder')"
        :clear-label="t('common.clear')"
        class="w-full max-w-md min-w-0"
      >
        <template #suffix>
          <button
            type="button"
            class="btn-ghost btn-xs shrink-0"
            :title="sortTitle"
            @click="cycleSort"
          >
            {{ sortShortLabel }}
          </button>
        </template>
      </SearchInput>
    </AppHeaderPortal>

    <!-- 顶部操作区：居中分类筛选胶囊 + 右侧合并编辑/新建按钮组 -->
    <section class="pt-1 pb-4 flex flex-wrap items-center justify-center gap-2.5 sm:grid sm:grid-cols-[1fr_auto_1fr] sm:items-center">
      <div class="hidden sm:block" />

      <div
        v-if="allCategories.length > 0"
        class="flex items-center gap-1.5 overflow-x-auto no-scrollbar max-w-full py-0.5 px-1 sm:justify-self-center"
      >
        <button
          type="button"
          class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap"
          :class="activeCategory === 'ALL' ? 'ui-pill-active' : ''"
          @click="activeCategory = 'ALL'"
        >
          {{ t('allApps.allCat', { count: portal.apps.length }) }}
        </button>
        <button
          v-for="cat in allCategories"
          :key="cat"
          type="button"
          class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap"
          :class="activeCategory === cat ? 'ui-pill-active' : ''"
          @click="activeCategory = cat"
        >
          {{ localizeCategory(cat) }}
        </button>
      </div>
      <span v-else class="hidden sm:block" />

      <div class="my-capsule h-[36px] px-1 inline-flex items-center gap-0.5 shrink-0 sm:justify-self-end">
        <button
          type="button"
          :class="editMode ? 'btn-primary !h-[28px] !px-3' : 'btn-ghost btn-sm'"
          @click="toggleEditMode"
        >
          <Check v-if="editMode" class="w-3.5 h-3.5" />
          <Pencil v-else class="w-3.5 h-3.5" />
          <span>{{ editMode ? t('allApps.doneEdit') : t('allApps.editMode') }}</span>
        </button>

        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

        <button
          type="button"
          class="btn-ghost btn-sm"
          @click="openCreateModal"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('allApps.newApp') }}</span>
        </button>
      </div>
    </section>

    <!-- macOS Launchpad 无边框大图标网格 -->
    <section v-if="filteredApps.length === 0" class="flex-1 flex items-center justify-center py-16 text-sm text-zinc-400">
      {{ t('allApps.empty') }}
    </section>

    <section
      v-else
      class="flex-1 px-2 sm:px-6 pt-3 pb-6"
    >
      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 lg:grid-cols-6 gap-2.5 sm:gap-3">
        <div
          v-for="app in filteredApps"
          :key="app.id"
          class="lp-tile group relative rounded-2xl border px-2.5 pt-4 pb-3 flex flex-col items-center gap-2.5 cursor-pointer transition-all duration-150"
          :class="
            editMode && selectedIds.has(app.id)
              ? 'bg-sky-500/14 border-sky-400/40 shadow-[inset_0_1px_0_rgba(255,255,255,0.12)]'
              : 'bg-transparent border-transparent hover:bg-[var(--my-canvas-row-hover)] hover:border-[var(--my-canvas-border)]'
          "
          @click="handleTileClick(app)"
        >
          <!-- 编辑模式左上角：统一多选复选框（仅自定义应用） -->
          <input
            v-if="editMode && !app.is_system"
            type="checkbox"
            :checked="selectedIds.has(app.id)"
            :aria-label="localizeAppTitle(app)"
            class="ui-checkbox absolute top-2 left-2 z-20"
            @click.stop="toggleSelect(app.id)"
          />

          <!-- 编辑模式右上角：统一玻璃胶囊操作按钮组（稳固不随图标微摇） -->
          <div
            v-if="editMode"
            class="absolute top-1.5 right-1.5 z-20 my-capsule h-7 px-0.5 inline-flex items-center gap-0.5"
            @click.stop
          >
            <button
              type="button"
              :title="t('common.edit')"
              :aria-label="t('common.edit')"
              class="btn-ghost btn-icon-xs"
              @click.stop="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </button>
            <button
              type="button"
              :disabled="app.is_system"
              :title="app.is_system ? t('allApps.coreProtectedHint') : t('common.delete')"
              :aria-label="app.is_system ? t('allApps.coreProtectedHint') : t('common.delete')"
              class="btn-ghost btn-icon-xs"
              :class="app.is_system ? 'opacity-35 cursor-not-allowed' : 'hover:!bg-rose-500/18 hover:!text-rose-400'"
              @click.stop="!app.is_system && deleteSingleApp(app)"
            >
              <Trash2 class="w-3 h-3" />
            </button>
          </div>

          <div class="lp-squircle-wrap relative">
            <!-- Squircle 应用大图标 -->
            <AppIcon
              :icon="app.icon"
              :accent="app.accent"
              size="xl"
              class="lp-squircle"
            />
            <span
              v-if="!editMode && app.url === '/apps/anydrop' && telemetry.anydropUnread > 0"
              class="keep-light-text absolute -top-1.5 -right-1.5 z-20 min-w-[20px] h-5 px-1.5 rounded-full bg-rose-500 text-white text-[11px] font-semibold flex items-center justify-center shadow-md ring-2 ring-[#0e1118]/70"
            >
              {{ telemetry.anydropUnread > 99 ? '99+' : telemetry.anydropUnread }}
            </span>
            <span
              v-else-if="!editMode && portal.getAppStackState(app)"
              :title="
                portal.getAppStackState(app) === 'running'
                  ? '运行中'
                  : portal.getAppStackState(app) === 'stopped'
                    ? '未启动'
                    : '容器不存在'
              "
              class="absolute -bottom-0.5 -right-0.5 z-20 w-3 h-3 rounded-full ring-2 ring-[#0e1118]/80"
              :class="
                portal.getAppStackState(app) === 'running'
                  ? 'bg-emerald-400'
                  : portal.getAppStackState(app) === 'stopped'
                    ? 'bg-amber-400'
                    : 'bg-rose-400'
              "
            />
          </div>

          <span class="text-xs sm:text-[13px] font-medium text-zinc-100 leading-tight text-center line-clamp-2 max-w-[96px]">
            {{ localizeAppTitle(app) }}
          </span>
        </div>
      </div>
    </section>

    <!-- 底部悬浮批量删除胶囊 -->
    <div v-if="editMode && selectedDeletableCount > 0" class="pb-3 flex justify-center">
      <div class="my-capsule h-[38px] px-1.5 inline-flex items-center gap-1 text-xs">
        <span class="px-2.5 font-medium text-zinc-200">
          {{ t('allApps.selectedCount', { count: selectedDeletableCount }) }}
        </span>
        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
        <button
          type="button"
          :disabled="batchBusy"
          class="btn-ghost btn-sm hover:!bg-rose-500/18 hover:!text-rose-400"
          @click="runBatchDelete"
        >
          <Trash2 class="w-3.5 h-3.5 text-rose-400" />
          <span>{{ t('allApps.batchDelete') }}</span>
        </button>
        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
        <button
          type="button"
          class="btn-ghost btn-sm"
          @click="clearSelection"
        >
          {{ t('common.cancel') }}
        </button>
      </div>
    </div>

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
import { Check, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import AppIcon from '@/components/AppIcon.vue'
import SearchInput from '@/components/SearchInput.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const searchQuery = ref('')
const activeCategory = ref('ALL')
const sortBy = ref<'created_desc' | 'created_asc' | 'name_asc' | 'name_desc'>('created_desc')
const editMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())
const batchBusy = ref(false)

const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)

const allCategories = computed(() => {
  const seen = new Set<string>()
  const list: string[] = []
  for (const a of portal.apps) {
    const c = (a.category || '').trim()
    if (c && !seen.has(c)) {
      seen.add(c)
      list.push(c)
    }
  }
  return list
})

const sortShortLabel = computed(() => {
  switch (sortBy.value) {
    case 'created_asc':
      return t('allApps.sortShortAsc')
    case 'name_asc':
      return t('allApps.sortShortNameAsc')
    case 'name_desc':
      return t('allApps.sortShortNameDesc')
    default:
      return t('allApps.sortShortDesc')
  }
})

const sortTitle = computed(() => {
  switch (sortBy.value) {
    case 'created_asc':
      return t('allApps.sortCreatedAsc')
    case 'name_asc':
      return t('allApps.sortNameAsc')
    case 'name_desc':
      return t('allApps.sortNameDesc')
    default:
      return t('allApps.sortCreatedDesc')
  }
})

function cycleSort() {
  const order: Array<'created_desc' | 'created_asc' | 'name_asc' | 'name_desc'> = [
    'created_desc',
    'created_asc',
    'name_asc',
    'name_desc',
  ]
  const idx = order.indexOf(sortBy.value)
  sortBy.value = order[(idx + 1) % order.length] ?? 'created_desc'
}

const filteredApps = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const base = portal.apps.filter((a) => {
    if (activeCategory.value !== 'ALL' && a.category !== activeCategory.value) return false
    if (!q) return true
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

<style scoped>
.lp-squircle {
  position: relative;
  overflow: hidden;
  transition: transform 0.22s cubic-bezier(0.22, 1, 0.36, 1), box-shadow 0.22s ease;
}

.lp-squircle::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.26) 0%,
    rgba(255, 255, 255, 0.03) 45%,
    rgba(0, 0, 0, 0.12) 100%
  );
  pointer-events: none;
}

.lp-tile:hover .lp-squircle {
  transform: translateY(-4px) scale(1.06);
}

.lp-tile:active .lp-squircle {
  transform: translateY(-1px) scale(0.98);
}

@keyframes lp-jiggle {
  0%,
  100% {
    transform: rotate(-1.4deg);
  }
  50% {
    transform: rotate(1.4deg);
  }
}

.is-editing .lp-tile:nth-child(odd) .lp-squircle-wrap {
  animation: lp-jiggle 0.28s ease-in-out infinite;
}

.is-editing .lp-tile:nth-child(even) .lp-squircle-wrap {
  animation: lp-jiggle 0.31s ease-in-out infinite reverse;
}

.is-editing .lp-tile:hover .lp-squircle {
  transform: none;
}
</style>
