import { defineStore } from 'pinia'
import { computed, reactive, ref, watch } from 'vue'
import type { components } from '@/api/generated/schema'
import type { FileReference } from '@/utils/serverFiles'
import { useSessionStore } from './session'

type AgentAttachment = components['schemas']['AgentAttachment']

export interface TaskCommentDraft {
  text: string
  approvalMode: string
  attachments: AgentAttachment[]
  references?: FileReference[]
}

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
  const commentDrafts = reactive<Record<number, TaskCommentDraft>>({})
  const session = useSessionStore()
  const summaryKey = computed(() => session.user &&
    'mingyue.agents.collapsed.' + session.user.id + '.' + session.user.created_at)
  const collapsed = reactive(new Set<number>())

  watch(summaryKey, key => {
    for (const id of Object.keys(commentDrafts)) delete commentDrafts[Number(id)]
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
    if (activeTaskId.value !== taskId) {
      taskPaneScrollTop.value = 0
    }
    activeTaskId.value = taskId
    persist()
  }

  function setScrollTop(top: number) {
    taskPaneScrollTop.value = Math.max(0, Math.round(top))
  }

  function saveDraft(taskId: number, draft: TaskCommentDraft) {
    if (!taskId) return
    if (!draft.text.trim() && draft.attachments.length === 0 && !draft.references?.length && !draft.approvalMode) {
      delete commentDrafts[taskId]
      return
    }
    commentDrafts[taskId] = {
      text: draft.text,
      approvalMode: draft.approvalMode,
      attachments: [...draft.attachments],
      ...(draft.references?.length && { references: [...draft.references] }),
    }
  }

  function getDraft(taskId: number): TaskCommentDraft | null {
    return commentDrafts[taskId] ?? null
  }

  function clearDraft(taskId: number) {
    delete commentDrafts[taskId]
  }

  return {
    activeView,
    selectedProjectId,
    statusFilter,
    searchQuery,
    activeTaskId,
    taskPaneScrollTop,
    commentDrafts,
    isSummaryCollapsed,
    setSummaryCollapsed,
    setScope,
    setStatusFilter,
    setActiveTask,
    setScrollTop,
    saveDraft,
    getDraft,
    clearDraft,
  }
})
