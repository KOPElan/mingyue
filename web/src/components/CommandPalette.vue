<template>
  <Teleport to="body">
    <div
      v-if="portal.paletteOpen"
      class="fixed inset-0 z-50 flex items-start justify-center pt-[14vh] px-4 bg-black/65 backdrop-blur-sm"
      @click.self="close"
    >
      <div class="fluent-acrylic w-full max-w-xl rounded-2xl overflow-hidden border border-white/15">
        <div class="flex items-center gap-3 px-4 py-3.5 border-b border-white/10">
          <Search class="w-4 h-4 ui-accent-text shrink-0" />
          <input
            ref="inputRef"
            v-model="query"
            type="text"
            :placeholder="t('palette.placeholder')"
            class="w-full bg-transparent text-sm text-white placeholder-zinc-500 focus:outline-none"
            @keydown.esc="close"
            @keydown.enter="activateFirst"
          />
          <kbd class="px-2 py-0.5 text-[11px] rounded bg-white/10 text-zinc-400">ESC</kbd>
        </div>

        <div class="max-h-80 overflow-y-auto p-2">
          <div v-if="filtered.length === 0" class="py-8 text-center text-sm text-zinc-500">
            {{ t('palette.empty') }}
          </div>
          <button
            v-for="item in filtered"
            :key="item.key"
            type="button"
            class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-white/10 text-left transition-colors"
            @click="activate(item)"
          >
            <AppIcon :icon="item.icon" :accent="item.accent" size="sm" />
            <div class="flex-1 min-w-0">
              <div class="text-sm font-medium text-zinc-100 truncate">{{ item.title }}</div>
              <div class="text-xs text-zinc-400 truncate">{{ item.subtitle }}</div>
            </div>
            <span class="text-[11px] px-2 py-0.5 rounded-full bg-white/5 text-zinc-400">
              {{ item.badge }}
            </span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { Search } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'

const { t } = useI18n()
const portal = usePortalStore()
const router = useRouter()
const query = ref('')
const inputRef = ref<HTMLInputElement | null>(null)

interface PaletteItem {
  key: string
  title: string
  subtitle: string
  icon: string
  accent: string
  badge: string
  action: () => void
}

const allItems = computed<PaletteItem[]>(() => {
  const staticItems: PaletteItem[] = [
    {
      key: 'nav-home',
      title: t('palette.homeTitle'),
      subtitle: t('palette.homeSub'),
      icon: 'globe',
      accent: 'sky',
      badge: t('palette.portalBadge'),
      action: () => router.push('/'),
    },
    {
      key: 'nav-features',
      title: t('layout.navFeatures'),
      subtitle: t('palette.featuresSub'),
      icon: 'shield-check',
      accent: 'cyan',
      badge: t('palette.settingsBadge'),
      action: () => {
        portal.closeModalApp()
        void router.push('/system/features')
      },
    },
    {
      key: 'nav-portal-settings',
      title: t('layout.navPortal'),
      subtitle: t('palette.portalSettingsSub'),
      icon: 'settings',
      accent: 'sky',
      badge: t('palette.settingsBadge'),
      action: () => {
        portal.closeModalApp()
        void router.push('/system/portal')
      },
    },
    {
      key: 'nav-account-settings',
      title: t('layout.navAccount'),
      subtitle: t('palette.accountSub'),
      icon: 'settings',
      accent: 'slate',
      badge: t('palette.settingsBadge'),
      action: () => {
        portal.closeModalApp()
        void router.push('/system/account')
      },
    },
    {
      key: 'nav-app-settings',
      title: t('layout.navApps'),
      subtitle: t('palette.appsSub'),
      icon: 'settings',
      accent: 'indigo',
      badge: t('palette.settingsBadge'),
      action: () => {
        portal.closeModalApp()
        void router.push('/system/apps')
      },
    },
  ]

  const appItems: PaletteItem[] = portal.apps.map((a) => ({
    key: `app-${a.id}`,
    title: localizeAppTitle(a),
    subtitle: localizeAppSubtitle(a),
    icon: a.icon,
    accent: a.accent,
    badge: localizeCategory(a.category),
    action: () => {
      portal.launchApp(a, router)
    },
  }))

  return [...staticItems, ...appItems]
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return allItems.value
  return allItems.value.filter(
    (i) =>
      i.title.toLowerCase().includes(q) ||
      i.subtitle.toLowerCase().includes(q) ||
      i.badge.toLowerCase().includes(q),
  )
})

function close() {
  portal.paletteOpen = false
  query.value = ''
}

function activate(item: PaletteItem) {
  item.action()
  close()
}

function activateFirst() {
  const first = filtered.value[0]
  if (first) activate(first)
}

function handleKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    portal.paletteOpen = !portal.paletteOpen
  }
}

watch(
  () => portal.paletteOpen,
  async (open) => {
    if (open) {
      await nextTick()
      inputRef.value?.focus()
    }
  },
)

onMounted(() => window.addEventListener('keydown', handleKeydown))
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))
</script>
