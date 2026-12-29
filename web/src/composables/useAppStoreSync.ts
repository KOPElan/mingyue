import { computed, onBeforeUnmount, ref, shallowRef, type Ref } from 'vue'
import { apiClient, type Schemas } from '@/api/client'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

type Source = Schemas['Source']
type Status = Schemas['AppStoreSourcesOutputBody']
type Catalog = Schemas['ListAppStoreAppsOutputBody']

function catalogKey(sources: Source[]) {
  return JSON.stringify(sources.map(s => [s.id, s.catalog_version, s.app_count]))
}

// The chips belong to the displayed catalog. Polling must not replace their
// counts until the corresponding list has actually been loaded.
export function useAppStoreSync(sourceFilter: Ref<string>, reload: () => Promise<void>) {
  const { t } = useI18n()
  const toast = useToastStore()
  const enabledSources = shallowRef<Source[]>([])
  const syncing = ref(false)
  const pendingVersion = ref<string>()
  const updateAvailable = computed(() => pendingVersion.value !== undefined)
  const syncError = ref('')
  const pendingIds = ref<string[]>([])
  const hasAnyCachedApps = computed(() => enabledSources.value.some(s => s.app_count > 0))
  const hasSelectedApps = computed(() => enabledSources.value.some(s =>
    (!sourceFilter.value || s.id === sourceFilter.value) && s.app_count > 0,
  ))
  const waitingForCatalog = computed(() => syncing.value && !hasSelectedApps.value &&
    (!sourceFilter.value || !pendingIds.value.length || pendingIds.value.includes(sourceFilter.value)))
  let timer: ReturnType<typeof setTimeout> | undefined
  let disposed = false
  let opened = false

  function acceptCatalog(data: Catalog, requestedVersion?: string) {
    enabledSources.value = (data.sources ?? []).filter(s => s.enabled)
    // A second source may have finished while the user was reloading.
    if (pendingVersion.value === requestedVersion || pendingVersion.value === catalogKey(enabledSources.value)) {
      pendingVersion.value = undefined
    }
    if (opened) return
    opened = true
    if (data.refresh_due) void startSync(false)
    else if (data.syncing) void startSync(false, data)
  }

  async function startSync(manual: boolean, existing?: Status) {
    if (syncing.value || disposed) return
    syncing.value = true
    syncError.value = ''
    // First load and explicit refresh fill the grid as each source arrives.
    // An automatic refresh of an existing catalog keeps the reader's place.
    const progressive = manual || !hasAnyCachedApps.value
    let failures = 0

    async function check(first?: Status) {
      if (disposed) return
      try {
        const data = first ?? (await apiClient.GET('/api/v1/appstore/sources')).data
        if (disposed) return
        if (!data) throw new Error()
        failures = 0
        const active = (data.sources ?? []).filter(s => s.enabled)
        pendingIds.value = active.filter(s => s.syncing).map(s => s.id)
        const available = catalogKey(active)
        const firstForSelection = !hasSelectedApps.value &&
          active.some(s => s.id === sourceFilter.value && s.app_count > 0)
        if (available === catalogKey(enabledSources.value)) {
          pendingVersion.value = undefined
        } else if (progressive || firstForSelection) {
          await reload()
        } else {
          pendingVersion.value = available
        }
        if (disposed) return
        if (!data.syncing) {
          syncing.value = false
          const failed = active.filter(s => s.last_error).map(s => s.name)
          if (failed.length) syncError.value = t('store.sourcesFailed', { names: failed.join(', ') })
          else if (manual) toast.success(t('store.syncDone'))
          return
        }
      } catch {
        if (disposed) return
        if (++failures >= 3) {
          syncError.value = t('store.syncFailed')
          syncing.value = false
          pendingIds.value = []
          return
        }
      }
      timer = setTimeout(() => void check(), 2000)
    }

    try {
      const status = existing ?? (await apiClient.POST('/api/v1/appstore/sync', {
        body: manual ? {} : { only_if_stale: true },
      })).data
      if (disposed) return
      if (!status) throw new Error()
      await check(status)
    } catch {
      if (!disposed) {
        syncing.value = false
        syncError.value = t('store.syncFailed')
      }
    }
  }

  onBeforeUnmount(() => {
    disposed = true
    clearTimeout(timer)
  })

  return {
    enabledSources, hasAnyCachedApps, syncing, pendingIds, waitingForCatalog, updateAvailable, syncError,
    acceptCatalog, pendingVersion, syncAllSources: () => startSync(true),
  }
}
