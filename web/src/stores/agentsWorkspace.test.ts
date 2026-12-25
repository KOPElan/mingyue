import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useAgentsWorkspaceStore } from './agentsWorkspace'

describe('useAgentsWorkspaceStore', () => {
  beforeEach(() => {
    sessionStorage.clear()
    setActivePinia(createPinia())
  })

  it('defaults to overview and migrates legacy inbox snapshots', () => {
    const fresh = useAgentsWorkspaceStore()
    expect(fresh.activeView).toBe('overview')

    sessionStorage.setItem('mingyue.agents.workspace.v1', JSON.stringify({ activeView: 'inbox' }))
    setActivePinia(createPinia())
    const migrated = useAgentsWorkspaceStore()
    expect(migrated.activeView).toBe('overview')
  })

  it('persists scope, active task, scroll offset, and per-task comment drafts across remounts', () => {
    const store = useAgentsWorkspaceStore()
    store.setScope('project', 7)
    store.setStatusFilter('in_review')
    store.setActiveTask(42)
    store.setScrollTop(360)
    store.saveDraft(42, {
      text: '请补充测试用例 @{agent:codex}',
      approvalMode: 'unattended',
      attachments: [],
    })

    expect(store.getDraft(42)?.text).toBe('请补充测试用例 @{agent:codex}')
    expect(store.taskPaneScrollTop).toBe(360)

    // 新 Pinia 实例模拟页面重新挂载，验证 sessionStorage 恢复基础视图与当前任务
    setActivePinia(createPinia())
    const restored = useAgentsWorkspaceStore()
    expect(restored.activeView).toBe('project')
    expect(restored.selectedProjectId).toBe(7)
    expect(restored.statusFilter).toBe('in_review')
    expect(restored.activeTaskId).toBe(42)
  })
})
