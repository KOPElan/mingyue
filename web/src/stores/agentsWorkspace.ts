import { defineStore } from 'pinia'
import { reactive, ref } from 'vue'
import type { components } from '@/api/generated/schema'

type AgentAttachment = components['schemas']['AgentAttachment']

export interface TaskCommentDraft {
  text: string
  approvalMode: string
  attachments: AgentAttachment[]
}

const STORAGE_KEY = 'mingyue.agents.workspace.v1'

interface PersistedSnapshot {
  activeView?: 'inbox' | 'all' | 'project'
  selectedProjectId?: number
  statusFilter?: 'open_group' | 'in_review' | 'closed' | ''
  activeTaskId?: number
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

  const activeView = ref<'inbox' | 'all' | 'project'>(init.activeView ?? 'inbox')
  const selectedProjectId = ref<number>(init.selectedProjectId ?? 0)
  const statusFilter = ref<'open_group' | 'in_review' | 'closed' | ''>(init.statusFilter ?? 'open_group')
  const searchQuery = ref<string>('')
  const activeTaskId = ref<number>(init.activeTaskId ?? 0)
  const taskPaneScrollTop = ref<number>(0)
  const commentDrafts = reactive<Record<number, TaskCommentDraft>>({})

  function persist() {
    saveSnapshot({
      activeView: activeView.value,
      selectedProjectId: selectedProjectId.value,
      statusFilter: statusFilter.value,
      activeTaskId: activeTaskId.value,
    })
  }

  function setScope(view: 'inbox' | 'all' | 'project', projectId: number) {
    activeView.value = view
    selectedProjectId.value = projectId
    persist()
  }

  function setStatusFilter(val: 'open_group' | 'in_review' | 'closed' | '') {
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
    if (!draft.text.trim() && draft.attachments.length === 0 && !draft.approvalMode) {
      delete commentDrafts[taskId]
      return
    }
    commentDrafts[taskId] = {
      text: draft.text,
      approvalMode: draft.approvalMode,
      attachments: [...draft.attachments],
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
    setScope,
    setStatusFilter,
    setActiveTask,
    setScrollTop,
    saveDraft,
    getDraft,
    clearDraft,
  }
})
