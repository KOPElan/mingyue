import { MySplitLayout } from '@mingyue-ui/vue'
import { mount, flushPromises, enableAutoUnmount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
enableAutoUnmount(afterEach)
HTMLElement.prototype.scrollTo = vi.fn()
beforeEach(() => {
  sessionStorage.clear()
  setActivePinia(createPinia())
})
afterEach(() => vi.restoreAllMocks())
export function gate() {
  let resolve
  let promise = new Promise((r) => (resolve = r))
  return { resolve, promise }
}
export async function setup(component, stubs = {}) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: {} }],
  })
  await router.push('/')
  const get = vi.spyOn(apiClient, 'GET').mockImplementation(async (p) => {
    if (p.endsWith('/topics'))
      return {
        data: {
          topics: [
            { id: 1, name: 'First' },
            { id: 2, name: 'Second' },
          ],
        },
      }
    if (p === '/api/v1/portal/home') return { data: { settings: {}, apps: [] } }
    if (p.endsWith('/status')) return { data: { enabled: true } }
    return { data: null }
  })
  const w = mount(component, {
    shallow: true,
    global: {
      plugins: [router],
      components: { MySplitLayout },
      directives: { 'my-glass': {} },
      stubs: {
        teleport: true,
        AgentMentionEditor: false,
        MySuggestionList: false,
        AppWorkspace: { template: '<div><slot name="sidebar" /><slot /></div>' },
        MySidebar: false,
        MySplitLayout: false,
        MyGlass: false,
        MyCard: false,
        MyPanel: false,
        MyCapsule: false,
        ...stubs,
      },
    },
  })
  await flushPromises()
  return { w, s: w.vm.$.setupState, get }
}
