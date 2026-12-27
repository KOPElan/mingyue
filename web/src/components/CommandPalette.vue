<template>
  <MyCommandPalette
    v-model:open="portal.paletteOpen"
    :items="commandItems"
    :placeholder="t('palette.placeholder')"
    :empty-text="t('palette.empty')"
    @select="onSelect"
  >
    <template #item-icon="{ item }">
      <AppIcon
        :icon="itemMeta[item.id]?.icon || 'globe'"
        :accent="itemMeta[item.id]?.accent || 'sky'"
        size="sm"
      />
    </template>
  </MyCommandPalette>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { MyCommandPalette, type MyCommandItem } from '@mingyue-ui/vue'
import AppIcon from '@/components/AppIcon.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'

const { t } = useI18n()
const portal = usePortalStore()
const router = useRouter()

interface PaletteEntry {
  item: MyCommandItem
  icon: string
  accent: string
  action: () => void
}

const entries = computed<PaletteEntry[]>(() => {
  const staticEntries: PaletteEntry[] = [
    {
      item: {
        id: 'nav-home',
        title: t('palette.homeTitle'),
        subtitle: t('palette.homeSub'),
        badge: t('palette.portalBadge'),
      },
      icon: 'globe',
      accent: 'sky',
      action: () => router.push('/'),
    },
    {
      item: {
        id: 'nav-features',
        title: t('layout.navFeatures'),
        subtitle: t('palette.featuresSub'),
        badge: t('palette.settingsBadge'),
      },
      icon: 'shield-check',
      accent: 'cyan',
      action: () => {
        portal.closeModalApp()
        void router.push('/system/features')
      },
    },
    {
      item: {
        id: 'nav-portal-settings',
        title: t('layout.navPortal'),
        subtitle: t('palette.portalSettingsSub'),
        badge: t('palette.settingsBadge'),
      },
      icon: 'settings',
      accent: 'sky',
      action: () => {
        portal.closeModalApp()
        void router.push('/system/portal')
      },
    },
    {
      item: {
        id: 'nav-account-settings',
        title: t('layout.navAccount'),
        subtitle: t('palette.accountSub'),
        badge: t('palette.settingsBadge'),
      },
      icon: 'settings',
      accent: 'slate',
      action: () => {
        portal.closeModalApp()
        void router.push('/system/account')
      },
    },
    {
      item: {
        id: 'nav-app-settings',
        title: t('layout.navApps'),
        subtitle: t('palette.appsSub'),
        badge: t('palette.settingsBadge'),
      },
      icon: 'settings',
      accent: 'indigo',
      action: () => {
        portal.closeModalApp()
        void router.push('/system/apps')
      },
    },
  ]

  const appEntries: PaletteEntry[] = portal.apps.map((a) => ({
    item: {
      id: `app-${a.id}`,
      title: localizeAppTitle(a),
      subtitle: localizeAppSubtitle(a),
      badge: localizeCategory(a.category),
      keywords: [a.category],
    },
    icon: a.icon,
    accent: a.accent,
    action: () => {
      portal.launchApp(a, router)
    },
  }))

  return [...staticEntries, ...appEntries]
})

const commandItems = computed<MyCommandItem[]>(() => entries.value.map((e) => e.item))

const itemMeta = computed<Record<string, { icon: string; accent: string; action: () => void }>>(() => {
  const map: Record<string, { icon: string; accent: string; action: () => void }> = {}
  for (const e of entries.value) {
    map[e.item.id] = { icon: e.icon, accent: e.accent, action: e.action }
  }
  return map
})

function onSelect(item: MyCommandItem) {
  itemMeta.value[item.id]?.action()
}
</script>
