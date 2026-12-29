import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import AgentCLIInstaller from './AgentCLIInstaller.vue'
import { gate, setup } from '@/pages/pageTestHarness'
import Settings from '@/pages/AgentSettingsPage.vue'

const missing = { id: 'copilot', name: 'Copilot', install_command: 'curl -fsSL https://gh.io/copilot-install | bash' }
const status = (stage, reason) => ({ data: { stage, reason, cli_type: 'copilot' } })
afterEach(() => vi.useRealTimers())
async function page(agents = [missing], enabled = true) {
  const w = mount(AgentCLIInstaller, {
    props: { agents, enabled },
    global: { stubs: { teleport: true }, directives: { 'my-glass': {} } },
  })
  await flushPromises()
  return w
}
const click = (w, key) => w.findAll('button').find(b => b.text() === t(key)).trigger('click')

it('only starts on confirmation, sends no shell data, follows progress and rechecks once', async () => {
  vi.useFakeTimers()
  vi.spyOn(apiClient, 'GET').mockResolvedValueOnce(status(''))
    .mockResolvedValueOnce(status('installing')).mockResolvedValueOnce(status('verifying'))
    .mockResolvedValueOnce(status('success'))
  const request = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(request.promise)
  const w = await page()
  await click(w, 'agentSet.quickInstall')
  expect(w.text()).toContain(missing.install_command)
  await click(w, 'common.cancel')
  expect(post).not.toHaveBeenCalled()
  await click(w, 'agentSet.quickInstall')
  await click(w, 'agentSet.confirmInstall')
  await w.vm.$.setupState.start()
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][1].body).toEqual({ cli_type: 'copilot', confirm: true })
  request.resolve(status('downloading'))
  await flushPromises()
  expect(w.text()).toContain(t('agentSet.downloading'))
  for (const key of ['agentSet.installing', 'agentSet.verifying', 'agentSet.installSuccess']) {
    await vi.advanceTimersByTimeAsync(1000)
    expect(w.text()).toContain(t(key))
  }
  expect(w.emitted('refresh')).toHaveLength(1)
})
it('rejoins running installations, retries transient errors and stops on failure', async () => {
  vi.useFakeTimers()
  const get = vi.spyOn(apiClient, 'GET').mockResolvedValueOnce(status('installing'))
    .mockRejectedValueOnce(new Error('network')).mockResolvedValueOnce(status('failed', 'verify'))
  const w = await page()
  expect(w.text()).toContain(t('agentSet.installing'))
  await vi.advanceTimersByTimeAsync(1000)
  expect(w.text()).toContain(t('agentSet.reconnecting'))
  await vi.advanceTimersByTimeAsync(3000)
  expect(w.text()).toContain(t('agentSet.verifyFailed'))
  expect(w.emitted('refresh')).toHaveLength(1)
  await vi.advanceTimersByTimeAsync(3000)
  expect(get).toHaveBeenCalledTimes(3)
})
it('only offers installation for missing programs with an enabled feature and valid host', async () => {
  vi.spyOn(apiClient, 'GET').mockResolvedValue(status(''))
  const w = await page([missing], false)
  expect(w.text()).not.toContain(t('agentSet.quickInstall'))
  expect(w.text()).toContain('sudo mingyue feature enable agents')
  for (const override of [{ installed: true }, { binary_path: '/cli' }, { install_blocked: 'root' }]) {
    await w.setProps({ enabled: true, agents: [{ ...missing, ...override }] })
    expect(w.text()).not.toContain(t('agentSet.quickInstall'))
  }
  expect(w.text()).toContain(t('agentSet.root'))
})
it('does not overwrite unsaved path edits after rechecking installation', async () => {
  const { s, get } = await setup(Settings)
  s.settingsForm.codex_bin = '/local/edit'
  get.mockResolvedValueOnce({ data: { enabled: true, settings: { codex_bin: 'old' }, agents: [{ id: 'copilot', installed: true }] } })
  await s.refreshDetection()
  expect(s.detectedAgents[0].installed).toBe(true)
  expect(s.settingsForm.codex_bin).toBe('/local/edit')
})
