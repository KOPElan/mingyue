import { computed, shallowRef, ref } from 'vue'
import { apiClient, type NotificationItem } from '@/api/client'
import { t } from '@/i18n'
import { useToastStore } from '@/stores/toast'

export function useNotificationInbox() {
  const snapshot = shallowRef<NotificationItem[]>([])
  const activeTopic = ref(0)
  const toast = useToastStore()
  let session = new AbortController()
  let pending: Promise<void> | null = null
  let dirty = false

  function setActiveAnydropTopic(id: number) {
    activeTopic.value = id
  }

  // Mute the visible conversation on this device only. Viewing or sending a
  // message must not silently dismiss another device's notification.
  const notifications = computed(() => {
    if (!activeTopic.value) return snapshot.value
    const prefix = `/apps/anydrop?topic=${activeTopic.value}&`
    return snapshot.value.filter(n => n.read || n.source !== 'anydrop' || !n.link?.startsWith(prefix))
  })
  const unread = computed(() => notifications.value.filter(n => !n.read))
  const unreadNotifications = computed(() => unread.value.length)
  const anydropUnread = computed(() => unread.value.filter(n => n.source === 'anydrop').length)

  // SSE invalidates the inbox, it isn't a replay log. Fetch the full retained
  // history so a missed clear/read, eviction or reconnect also repairs badges.
  async function refresh(signal: AbortSignal) {
    do {
      dirty = false
      try {
        const { data } = await apiClient.GET('/api/v1/notifications', {
          params: { query: { limit: 200 } }, signal, cache: 'no-store',
        })
        if (!signal.aborted && !dirty && data) snapshot.value = data.items ?? []
      } catch {
        // Keep the last successful snapshot when offline.
      }
    } while (!signal.aborted && dirty)
    if (!signal.aborted) pending = null
  }

  function fetchNotifications() {
    if (pending) dirty = true
    else pending = refresh(session.signal)
    return pending
  }

  function resetInbox() {
    session.abort()
    session = new AbortController()
    pending = null
    dirty = false
    activeTopic.value = 0
    snapshot.value = []
  }

  async function change(write: (signal: AbortSignal) => Promise<{ error?: unknown }>) {
    const { signal } = session
    try {
      const { error } = await write(signal)
      if (signal.aborted) return
      if (error) toast.error(t('notify.updateFailed'))
      else await fetchNotifications()
    } catch {
      if (!signal.aborted) toast.error(t('notify.updateFailed'))
    }
  }

  function markNotificationRead(item: NotificationItem) {
    if (item.read) return
    return change(signal => apiClient.POST('/api/v1/notifications/read', {
      body: { ids: [item.id], all: false }, signal,
    }))
  }

  function markAllNotificationsRead() {
    return change(signal => apiClient.POST('/api/v1/notifications/read', {
      body: { all: true }, signal,
    }))
  }

  function clearNotifications(readOnly = false) {
    return change(signal => apiClient.DELETE('/api/v1/notifications', {
      params: { query: { read_only: readOnly } }, signal,
    }))
  }

  function subscribe(stream: EventSource) {
    const { signal } = session
    const reload = () => { void fetchNotifications() }
    stream.addEventListener('open', reload, { signal })
    stream.addEventListener('notification.created', reload, { signal })
    stream.addEventListener('notification.changed', reload, { signal })
    document.addEventListener('visibilitychange', () => {
      if (!document.hidden) reload()
    }, { signal })
  }

  return {
    subscribe, resetInbox, notifications, unreadNotifications, anydropUnread,
    setActiveAnydropTopic, fetchNotifications, markNotificationRead,
    markAllNotificationsRead, clearNotifications,
  }
}
