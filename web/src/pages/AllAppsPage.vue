<template>
  <div class="lp-root flex flex-col min-h-[420px] select-none" :class="{ 'is-editing': editMode }">
    <!-- 顶部操作区：居中 Spotlight 搜索框 + 右侧编辑/新建胶囊按钮 -->
    <section class="pt-1 pb-4 flex flex-col items-center gap-3.5">
      <div class="w-full flex flex-wrap items-center justify-center gap-2.5 sm:gap-3 relative">
        <!-- 居中搜索胶囊 -->
        <div class="relative w-full max-w-md flex-1 min-w-[210px]">
          <Search class="w-4 h-4 text-zinc-400 absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('allApps.searchPlaceholder')"
            class="ui-input !h-10 !pl-11 !pr-20 !rounded-full !text-sm"
          />
          <button
            type="button"
            class="absolute right-2.5 top-1/2 -translate-y-1/2 px-2.5 py-1 rounded-full text-[11px] font-medium bg-white/8 hover:bg-white/15 border border-white/10 text-zinc-300 transition-colors cursor-pointer"
            :title="sortTitle"
            @click="cycleSort"
          >
            {{ sortShortLabel }}
          </button>
        </div>

        <!-- 编辑 & 新建按钮 -->
        <div class="flex items-center gap-2 shrink-0 sm:absolute sm:right-0">
          <button
            type="button"
            :class="[
              editMode ? 'btn-primary btn-sm' : 'btn-secondary btn-sm',
              '!rounded-full !px-3.5',
            ]"
            @click="toggleEditMode"
          >
            <Check v-if="editMode" class="w-3.5 h-3.5" />
            <Pencil v-else class="w-3.5 h-3.5" />
            <span>{{ editMode ? t('allApps.doneEdit') : t('allApps.editMode') }}</span>
          </button>

          <button
            type="button"
            class="btn-soft btn-sm !rounded-full !px-3.5"
            @click="openCreateModal"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('allApps.newApp') }}</span>
          </button>
        </div>
      </div>

      <!-- 分类快速筛选胶囊 -->
      <div
        v-if="allCategories.length > 0"
        class="flex items-center gap-1.5 overflow-x-auto no-scrollbar max-w-full py-0.5 px-1"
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
    </section>

    <!-- macOS Launchpad 无边框大图标网格 -->
    <section v-if="filteredApps.length === 0" class="flex-1 flex items-center justify-center py-16 text-sm text-zinc-400">
      {{ t('allApps.empty') }}
    </section>

    <section
      v-else
      class="flex-1 px-2 sm:px-6 pt-3 pb-6"
    >
      <div class="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-6 gap-x-4 gap-y-7 sm:gap-x-6 sm:gap-y-8">
        <div
          v-for="app in filteredApps"
          :key="app.id"
          class="lp-tile group relative flex flex-col items-center gap-2.5 py-1 cursor-pointer"
          @click="handleTileClick(app)"
        >
          <div class="lp-squircle-wrap relative">
            <!-- 编辑模式左上角：自定义应用多选圆点 -->
            <button
              v-if="editMode && !app.is_system"
              type="button"
              class="absolute -top-1.5 -left-1.5 z-20 w-5 h-5 rounded-full flex items-center justify-center border transition-all cursor-pointer"
              :class="
                selectedIds.has(app.id)
                  ? 'bg-sky-500 border-sky-300 text-white shadow-sm'
                  : 'bg-black/50 border-white/30 text-transparent hover:border-white/60'
              "
              @click.stop="toggleSelect(app.id)"
            >
              <Check class="w-3 h-3" />
            </button>

            <!-- 编辑模式右上角：删除（仅自定义应用） -->
            <button
              v-if="editMode && !app.is_system"
              type="button"
              :title="t('common.delete')"
              class="keep-light-text absolute -top-1.5 -right-1.5 z-20 w-6 h-6 rounded-full bg-rose-600 hover:bg-rose-500 text-white border border-white/25 flex items-center justify-center shadow-lg transition-colors cursor-pointer"
              @click.stop="deleteSingleApp(app)"
            >
              <X class="w-3 h-3" />
            </button>

            <!-- 编辑模式右下角：编辑按钮（与删除分离防误触） -->
            <button
              v-if="editMode"
              type="button"
              :title="t('common.edit')"
              class="keep-light-text absolute -bottom-1.5 -right-1.5 z-20 w-6 h-6 rounded-full bg-zinc-900/90 hover:bg-blue-600 text-white border border-white/20 flex items-center justify-center shadow-lg transition-colors cursor-pointer"
              @click.stop="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </button>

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
      <div class="inline-flex items-center gap-3 px-4 py-2 rounded-full bg-rose-500/15 border border-rose-400/30 text-xs text-rose-200 shadow-lg">
        <span>{{ t('allApps.selectedCount', { count: selectedDeletableCount }) }}</span>
        <button
          type="button"
          :disabled="batchBusy"
          class="btn-danger btn-xs !rounded-full"
          @click="runBatchDelete"
        >
          <Trash2 class="w-3.5 h-3.5" />
          <span>{{ t('allApps.batchDelete') }}</span>
        </button>
        <button
          type="button"
          class="text-zinc-300 hover:text-white transition-colors cursor-pointer"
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
import { Check, Pencil, Plus, Search, Trash2, X } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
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
