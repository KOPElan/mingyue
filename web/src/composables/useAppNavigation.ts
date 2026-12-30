import { computed, inject, watch } from 'vue'
import { parseQuery, useRoute, useRouter, type LocationQuery } from 'vue-router'
import { usePortalStore } from '@/stores/portal'
import { normalizeCoreAppPath } from '@/utils/coreApps'

type RecordQuery = Record<string, string>

// Both notification links and direct page loads must name an exact, positive record ID.
function recordQuery(path: string, query: LocationQuery): RecordQuery | null {
  const keys = Object.keys(query)
  if (!keys.length) return {}
  const allowed = path === '/apps/agents' ? ['task'] : path === '/apps/anydrop' ? ['topic', 'message'] : []
  if (!allowed[0] || !keys.includes(allowed[0]) || keys.some((key) => !allowed.includes(key))) return null
  const result: RecordQuery = {}
  for (const key of keys) {
    const id = query[key]
    if (typeof id !== 'string' || !/^[1-9]\d*$/.test(id) || !Number.isSafeInteger(Number(id))) return null
    result[key] = id
  }
  return result
}

export function parseAppTarget(link: string) {
  // Never let URL resolution turn a protocol-relative path or traversal into a valid app.
  const [rawPath, search = '', extra] = link.trim().split('?')
  if (extra !== undefined) return null
  if (!rawPath?.startsWith('/') || rawPath.trim() !== rawPath) return null
  const path = normalizeCoreAppPath(rawPath)
  if (!path) return null
  const query = recordQuery(path, parseQuery(search))
  return query && { path, query }
}

export function useAppNavigation() {
  const portal = usePortalStore()
  const router = useRouter()
  const route = useRoute()

  function openAppTarget(link: string) {
    const target = parseAppTarget(link)
    if (!target) return false
    if (!portal.isMobile && portal.settings.app_launch_mode !== 'fullscreen' && !route.path.startsWith('/apps/')) {
      portal.openModalApp(target.path, target.query)
    } else {
      portal.closeModalApp()
      // A user may have changed selection inside an app since following this same link.
      void router.push({ ...target, force: true })
    }
    return true
  }

  return { openAppTarget }
}

// A modal has no URL. Keep navigation requests separate from the current selection
// so selecting a row can update its fullscreen destination without triggering another load.
export function useAppRecord(path: string, onRequest: () => void) {
  const inAppModal = inject<boolean>('inAppModal', false)
  const portal = usePortalStore()
  const route = useRoute()
  const isActive = computed(() => inAppModal
    ? portal.activeModalAppPath === path
    : route.path === path && !portal.activeModalAppPath)
  const requested = () => inAppModal ? portal.modalAppRequest : route.query
  watch(requested, () => {
    if (isActive.value) onRequest()
  })

  function syncModalRecord(query: RecordQuery) {
    if (inAppModal && portal.activeModalAppPath === path) portal.modalAppQuery = query
  }

  return { inAppModal, isActive, readRecord: () => recordQuery(path, requested()), syncModalRecord }
}
