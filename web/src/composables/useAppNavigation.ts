import { computed, inject, watch } from 'vue'
import { parseQuery, useRoute, useRouter, type LocationQuery } from 'vue-router'
import { usePortalStore } from '@/stores/portal'
import { normalizeCoreAppPath } from '@/utils/coreApps'

type RecordQuery = Record<string, string>

function positiveID(value: unknown): value is string {
  return typeof value === 'string' && /^[1-9]\d*$/.test(value) && Number.isSafeInteger(Number(value))
}

// Apply the same closed set of query shapes to page loads and in-app requests.
function recordQuery(path: string, query: LocationQuery): RecordQuery | null {
  // Reject inherited fields, including a parsed __proto__ parameter.
  const proto = Object.getPrototypeOf(query)
  if (proto !== null && proto !== Object.prototype) return null
  const keys = Object.keys(query)
  if (!keys.length) return {}
  if (path === '/apps/anydrop' && positiveID(query.topic)) {
    if (keys.length === 1) return { topic: query.topic }
    if (keys.length === 2 && positiveID(query.message)) return { topic: query.topic, message: query.message }
  }
  if (keys.length !== 1) return null
  if (path === '/apps/agents') {
    if (positiveID(query.task)) return { task: query.task }
    if (positiveID(query.project)) return { project: query.project }
  }
  if (path === '/apps/notes') {
    if (query.new === '1') return { new: '1' }
    if (typeof query.note === 'string' && /^[a-f0-9]{32}$/.test(query.note)) return { note: query.note }
  }
  return null
}

export function parseAppTarget(link: string) {
  // Never let URL resolution turn a protocol-relative path or traversal into a valid app.
  const [rawPath, search = '', extra] = link.split('?')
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
