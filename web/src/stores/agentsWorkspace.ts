import { defineStore } from 'pinia'
import { computed, reactive, ref, watch } from 'vue'
import type { components } from '@/api/generated/schema'
import type { FileReference } from '@/utils/serverFiles'
import { useSessionStore } from './session'

type AgentAttachment = components['schemas']['AgentAttachment']

export function draftFiles() {
  return {
    attachments: [] as AgentAttachment[],
    references: [] as FileReference[],
    uploads: 0,
  }
}

interface TaskBodyDraft extends ReturnType<typeof draftFiles> {
  title: string
  body: string
  approval_mode: string
  saving: boolean
}

export function newTaskDraft() {
  return {
    ...draftFiles(),
    text: '',
    approvalMode: '',
    sending: false,
    edit: null as TaskBodyDraft | null,
  }
}

type TaskDraft = ReturnType<typeof newTaskDraft>

const STORAGE_KEY = 'mingyue.agents.workspace.v1'

export type AgentWorkspaceView = 'overview' | 'all' | 'project'
export type AgentTaskStatusFilter = 'open_group' | 'queued' | 'waiting_approval' | 'in_review' | 'closed' | ''

interface PersistedSnapshot {
  activeView?: AgentWorkspaceView | 'inbox'
  selectedProjectId?: number
  statusFilter?: AgentTaskStatusFilter
  activeTaskId?: number
}

function normalizeView(view?: string): AgentWorkspaceView {
  if (view === 'all' || view === 'project' || view === 'overview') return view
  return 'overview'
}

function loadSnapshot(): PersistedSnapshot {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return {}
    return JSON.parse(raw) as PersistedSnapshot
  } catch {
    return {}
  }
}

function saveSnapshot(snap: PersistedSnapshot) {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(snap))
  } catch {
    // Ignore storage quota / privacy mode errors.
  }
}

export const useAgentsWorkspaceStore = defineStore('agentsWorkspace', () => {
  const init = loadSnapshot()

  const activeView = ref<AgentWorkspaceView>(normalizeView(init.activeView))
  const selectedProjectId = ref<number>(init.selectedProjectId ?? 0)
  const statusFilter = ref<AgentTaskStatusFilter>(init.statusFilter ?? 'open_group')
  const searchQuery = ref<string>('')
  const activeTaskId = ref<number>(init.activeTaskId ?? 0)
  const taskPaneScrollTop = ref<number>(0)
  // One live object per task, including while an upload or submit is in flight.
  // Never put drafts, attachment URLs or server paths in browser storage.
  const drafts = reactive(new Map<number, TaskDraft>())
  const session = useSessionStore()
  const owner = computed(() => session.user && session.user.id + '.' + session.user.created_at)
  const summaryKey = computed(() => owner.value && 'mingyue.agents.collapsed.' + owner.value)
  const collapsed = reactive(new Set<number>())

  watch(summaryKey, key => {
    drafts.clear()
    collapsed.clear()
    if (!key) return
    try {
      const ids = JSON.parse(localStorage.getItem(key) ?? '[]')
      if (Array.isArray(ids)) {
        for (const id of ids) if (Number.isSafeInteger(id) && id > 0) collapsed.add(id)
      }
    } catch { /* Ignore invalid or unavailable browser storage. */ }
  }, { immediate: true, flush: 'sync' })

  function isSummaryCollapsed(taskId: number) {
    return collapsed.has(taskId)
  }

  function setSummaryCollapsed(taskId: number, value: boolean) {
    if (!taskId || value === collapsed.has(taskId)) return
    if (value) collapsed.add(taskId)
    else collapsed.delete(taskId)
    if (!summaryKey.value) return
    try {
      if (collapsed.size) localStorage.setItem(summaryKey.value, JSON.stringify([...collapsed]))
      else localStorage.removeItem(summaryKey.value)
    } catch { /* Keep the preference in memory in private browsing mode. */ }
  }

  function persist() {
    saveSnapshot({
      activeView: activeView.value,
      selectedProjectId: selectedProjectId.value,
      statusFilter: statusFilter.value,
      activeTaskId: activeTaskId.value,
    })
  }

  function setScope(view: AgentWorkspaceView, projectId: number) {
    activeView.value = view
    selectedProjectId.value = projectId
    persist()
  }

  function setStatusFilter(val: AgentTaskStatusFilter) {
    statusFilter.value = val
    persist()
  }

  function setActiveTask(taskId: number) {
    const previous = activeTaskId.value
    if (activeTaskId.value !== taskId) {
      taskPaneScrollTop.value = 0
    }
    if (taskId && !drafts.has(taskId)) drafts.set(taskId, newTaskDraft())
    activeTaskId.value = taskId
    releaseDraft(previous)
    persist()
  }

  function setScrollTop(top: number) {
    taskPaneScrollTop.value = Math.max(0, Math.round(top))
  }

  function releaseDraft(taskId: number) {
    const draft = drafts.get(taskId)
    if (taskId !== activeTaskId.value && draft && !draft.edit && !draft.sending && !draft.uploads &&
        !draft.text.trim() && !draft.approvalMode && !draft.attachments.length && !draft.references.length) {
      drafts.delete(taskId)
    }
  }

  function getDraft(taskId: number) {
    return drafts.get(taskId) ?? null
  }

  function clearDraft(taskId: number) {
    drafts.delete(taskId)
  }

  return {
    activeView,
    selectedProjectId,
    statusFilter,
    searchQuery,
    activeTaskId,
    taskPaneScrollTop,
    owner,
    drafts,
    isSummaryCollapsed,
    setSummaryCollapsed,
    setScope,
    setStatusFilter,
    setActiveTask,
    setScrollTop,
    releaseDraft,
    getDraft,
    clearDraft,
  }
})
