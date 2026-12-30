import { computed, ref, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiClient, type Schemas } from '@/api/client'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useAgentTask } from '@/stores/agentTask'
import { t } from '@/i18n'
import { localGroups, recordGroups } from './sources'

export function useGlobalSearch() {
  const portal = usePortalStore()
  const session = useSessionStore()
  const telemetry = useTelemetryStore()
  const launcher = useAgentTask()
  const router = useRouter()
  const { openAppTarget } = useAppNavigation()
  const input = ref('')
  const query = computed(() => input.value.trim())
  const pending = ref(false)
  const failed = ref(false)
  const retry = ref(0)
  const tooLong = computed(() => Array.from(query.value).length > 64)
  const records = shallowRef<Schemas['SearchItem'][]>([])

  watch(() => session.user?.id, () => { portal.paletteOpen = false }, { flush: 'sync' })
  watch(() => portal.paletteOpen, open => {
    if (!open) input.value = ''
  }, { flush: 'sync' })

  watch([query, () => portal.paletteOpen, () => telemetry.featuresTick, retry], ([term, open], _, cleanup) => {
    records.value = []
    failed.value = false
    pending.value = false
    if (!open || !term || tooLong.value || !session.authenticated) return
    pending.value = true
    const controller = new AbortController()
    const { signal } = controller
    const timer = setTimeout(async () => {
      try {
        const { data } = await apiClient.POST('/api/v1/search', {
          body: { query: term }, signal, cache: 'no-store',
        })
        if (signal.aborted) return
        if (!data) throw new Error()
        records.value = data.items.filter(r => data.agents_enabled || r.kind === 'note')
      } catch {
        if (!signal.aborted) failed.value = true
      } finally {
        if (!signal.aborted) pending.value = false
      }
    }, 180)
    cleanup(() => {
      clearTimeout(timer)
      controller.abort()
    })
  }, { flush: 'sync' })

  const local = computed(() => localGroups(portal.apps, {
    launch: app => portal.launchApp(app, router),
    openTarget: openAppTarget,
    visit(path) {
      portal.closeModalApp()
      void router.push(path)
    },
    newTask: () => launcher.openAgentTask({ title: '', content: '' }),
  }))
  const groups = computed(() => {
    if (!query.value) return local.value
    const term = query.value.toLowerCase()
    const matches = local.value.map(group => ({
      label: group.label,
      items: group.items.filter(item =>
        [item.title, item.subtitle, item.badge, t(group.label), ...(item.keywords ?? [])]
          .some(value => value?.toLowerCase().includes(term)),
      ),
    }))
    // Prefer the actual app over a similarly named "New…" shortcut.
    const exact = (item: { title: string }) => Number(item.title.toLowerCase() === term)
    for (const group of matches) group.items.sort((a, b) => exact(b) - exact(a))
    matches.sort((a, b) => Number(b.items.some(exact)) - Number(a.items.some(exact)))
    return [...matches, ...recordGroups(records.value, openAppTarget)].filter(group => group.items.length)
  })
  return { input, query, pending, failed, tooLong, groups, refresh: () => retry.value++ }
}
