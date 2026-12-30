import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useAgentsWorkspaceStore } from './agentsWorkspace'
import { useSessionStore } from './session'

describe('useAgentsWorkspaceStore', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    setActivePinia(createPinia())
  })

  it('remembers only collapsed tasks across reloads and isolates accounts', () => {
    const owner = { id: 7, created_at: '2026-01-01', updated_at: '2026-01-01', username: 'owner', display_name: 'Owner' }
    const setUser = (id: number) => { useSessionStore().user = { ...owner, id } }
    setUser(7)
    const first = useAgentsWorkspaceStore()
    expect(first.isSummaryCollapsed(5)).toBe(false)
    first.setSummaryCollapsed(5, true)
    expect(first.isSummaryCollapsed(6)).toBe(false)
    setActivePinia(createPinia())
    const restored = useAgentsWorkspaceStore()
    setUser(7)
    expect(restored.isSummaryCollapsed(5)).toBe(true)
    setUser(9)
    expect(restored.isSummaryCollapsed(5)).toBe(false)
    setUser(7)
    expect(restored.isSummaryCollapsed(5)).toBe(true)
    restored.setSummaryCollapsed(5, false)
    expect(localStorage.length).toBe(0)
  })

  it('defaults to overview and migrates legacy inbox snapshots', () => {
    const fresh = useAgentsWorkspaceStore()
    expect(fresh.activeView).toBe('overview')

    sessionStorage.setItem('mingyue.agents.workspace.v1', JSON.stringify({ activeView: 'inbox' }))
    setActivePinia(createPinia())
    const migrated = useAgentsWorkspaceStore()
    expect(migrated.activeView).toBe('overview')
  })

  it('persists scope and active task but keeps drafts in memory only', () => {
    const store = useAgentsWorkspaceStore()
    store.setScope('project', 7)
    store.setStatusFilter('in_review')
    store.setActiveTask(42)
    store.setScrollTop(360)
    const draft = store.getDraft(42)!
    draft.text = '请补充测试用例 @{agent:codex}'
    draft.approvalMode = 'unattended'

    expect(store.getDraft(42)?.text).toBe('请补充测试用例 @{agent:codex}')
    expect(store.taskPaneScrollTop).toBe(360)

    // 新 Pinia 实例模拟页面重新挂载，验证 sessionStorage 恢复基础视图与当前任务
    setActivePinia(createPinia())
    const restored = useAgentsWorkspaceStore()
    expect(restored.activeView).toBe('project')
    expect(restored.selectedProjectId).toBe(7)
    expect(restored.statusFilter).toBe('in_review')
    expect(restored.activeTaskId).toBe(42)
    expect(restored.getDraft(42)).toBeNull()
  })
})
