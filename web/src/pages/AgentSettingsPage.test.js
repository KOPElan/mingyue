import { mount, flushPromises, enableAutoUnmount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import PathInput from '@/components/PathInput.vue'
import Settings from '@/pages/AgentSettingsPage.vue'
import Agents from '@/pages/AgentsPage.vue'
enableAutoUnmount(afterEach)
beforeEach(() => {
  sessionStorage.clear()
  setActivePinia(createPinia())
})
afterEach(() => vi.restoreAllMocks())
async function setup(C) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: {} }],
  })
  await router.push('/')
  const data = {
    enabled: true,
    agents: [
      {
        id: 'copilot',
        name: 'Copilot CLI',
        installed: true,
        binary_path: '/test/cli',
        error: 'PROBE_FAILED',
      },
      { id: 'antigravity', installed: false },
    ],
    profiles: [{ id: 100, slug: 'antigravity', name: 'AGY', enabled: true, cli_type: 'antigravity' }],
    settings: {
      antigravity_bin: '/a',
      copilot_bin: '/b',
      codex_bin: '/c',
      custom_env: { REVIEW_LABEL: 'abc' },
    },
  }
  vi.spyOn(apiClient, 'GET').mockImplementation(async (p) => ({ data: p.endsWith('/status') ? data : {} }))
  const w = mount(C, {
    shallow: true,
    global: {
      plugins: [router],
      directives: { 'my-glass': {} },
      stubs: {
        teleport: true, MyForm: false, MyFormField: false, MyPanel: false, MyCard: false,
        PathInput: false, MyPathInput: false, AgentCLIInstaller: false,
      },
    },
  })
  await flushPromises()
  return { w, s: w.vm.$.setupState }
}
it('CLI paths load and save independently', async () => {
  const { s, w } = await setup(Settings)
  const put = vi.spyOn(apiClient, 'PUT').mockResolvedValue({ data: { agents: [] } })
  const inputs = w.findAllComponents(PathInput).filter((input) => input.props('mode') === 'all')
  expect(inputs).toHaveLength(3)
  expect(new Set(inputs.map((input) => input.element.closest('.my-field'))).size).toBe(3)
  expect(w.get('input[name="antigravity_bin"]').element.value).toBe('/a')
  expect(w.get('input[name="codex_bin"]').element.value).toBe('/c')
  const copilot = w.get('input[name="copilot_bin"]')
  expect(copilot.element.value).toBe('/b')
  await copilot.setValue(' /b-new ')
  await s.saveSettings()
  expect(put.mock.calls[0][1].body).toMatchObject({
    antigravity_bin: '/a',
    codex_bin: '/c',
    copilot_bin: '/b-new',
  })
  expect(put.mock.calls[0][1].body).not.toHaveProperty('custom_env')
})
it('detection error visible alongside binary path', async () => {
  const { w } = await setup(Settings)
  expect(w.text().includes('/test/cli')).toBe(true)
  expect(w.text().includes('PROBE_FAILED')).toBe(true)
})
it('missing CLI not counted as dispatch-ready', async () => {
  const { s } = await setup(Agents)
  expect(s.enabledProfiles.map((x) => x.slug)).not.toContain('antigravity')
  expect(s.unavailableProfiles).toHaveLength(1)
  s.engines = [{ id: 'antigravity', installed: true, error: 'version failed' }]
  expect(s.enabledProfiles).toHaveLength(0)
  s.engines = [{ id: 'antigravity', installed: true }]
  expect(s.enabledProfiles.map((x) => x.slug)).toEqual(['antigravity'])
})
