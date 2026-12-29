import { flushPromises, mount } from '@vue/test-utils'
import { it, vi, expect } from 'vitest'
import { MySearchSelect } from '@mingyue-ui/vue'
import { gate, setup } from '@/pages/pageTestHarness'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import AgentModelPicker from './AgentModelPicker.vue'
import Settings from '@/pages/AgentSettingsPage.vue'
import Agents from '@/pages/AgentsPage.vue'

function picker(overrides = {}) {
  const wrapper = mount(AgentModelPicker, {
    props: {
      enabled: true, cli: 'codex', model: '', effort: '',
      'onUpdate:model': model => wrapper.setProps({ model }),
      'onUpdate:effort': effort => wrapper.setProps({ effort }),
      ...overrides,
    },
    global: { stubs: { MyPopover: true } },
  })
  return wrapper
}
const catalog = { data: { source: 'cli', models: [
  { id: 'alpha', name: 'A', default: true, efforts: ['low', 'high'] },
  { id: 'beta', name: 'Beta', efforts: ['medium'] },
] } }

it('leaves model choice with the CLI and limits effort to the selected model', async () => {
  const get = vi.spyOn(apiClient, 'GET').mockResolvedValue(catalog)
  const w = picker({ effort: 'high' })
  await flushPromises()
  expect(w.props('model')).toBe('')
  expect(w.get('select.my-select').text()).toContain('high')
  const select = w.getComponent(MySearchSelect)
  expect(select.props('options').map(o => o.value)).toEqual(['', 'alpha', 'beta'])
  expect(select.props('options')[2].label).toBe('Beta')
  select.vm.$emit('update:modelValue', 'beta')
  await flushPromises()
  expect(w.props('model')).toBe('beta')
  expect(w.props('effort')).toBe('')
  expect(w.get('select.my-select').text()).not.toContain('high')
  expect(w.get('select.my-select').text()).toContain('medium')
  await w.get('button[title]').trigger('click')
  expect(get.mock.calls[1][1].params.query).toEqual({ cli_type: 'codex', refresh: true })
})
it('retains private IDs and saved effort when discovery fails or offers only suggestions', async () => {
  vi.spyOn(apiClient, 'GET').mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({
    data: { source: 'reference', issue: 'login', models: [{ id: 'test', name: 'Test' }] },
  })
  const w = picker({ model: 'private', effort: 'high' })
  await flushPromises()
  expect(w.text()).toContain(t('agentSet.noCatalog'))
  await w.get('button[title]').trigger('click')
  await flushPromises()
  expect(w.text()).toContain(t('agentSet.loginFirst'))
  expect(w.text()).toContain(t('agentSet.referenceModels'))
  expect(w.get('select.my-select').element.value).toBe('high')
  await w.findAll('button').find(b => b.text() === t('agentSet.manualModel')).trigger('click')
  expect(w.get('input').element.value).toBe('private')
  await w.get('input').setValue('next')
  expect(w.props('effort')).toBe('')
})
it('aborts stale requests when changing CLI and does not probe locked features', async () => {
  const stale = gate()
  const get = vi.spyOn(apiClient, 'GET').mockReturnValueOnce(stale.promise)
    .mockResolvedValueOnce({ data: { source: 'cache', fetched_at: 10, models: [{ id: 'new', name: 'New' }] } })
  const w = picker()
  await w.setProps({ cli: 'copilot' })
  stale.resolve(catalog)
  await flushPromises()
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  expect(w.getComponent(MySearchSelect).props('options').map(o => o.value)).toEqual(['', 'new'])
  await w.setProps({ enabled: false })
  expect(w.text()).toContain(t('agentSet.enableFirst'))
  expect(get).toHaveBeenCalledTimes(2)
})
it('resets overrides only when switching engines', async () => {
  const { s } = await setup(Settings)
  s.openProfileModal({ cli_type: 'codex', model: 'private', reasoning_effort: 'low' })
  s.changeEngine('codex')
  expect(s.profileForm.model).toBe('private')
  s.changeEngine('copilot')
  expect(s.profileForm).toMatchObject({ cli_type: 'copilot', model: '', reasoning_effort: '' })
})
it('separates requested and reported settings for streaming and historical replies', async () => {
  const { s } = await setup(Agents)
  const rejected = { status: 'rejected', requested: 'A', reported: 'B', effort: 'high', effort_rejected: true }
  const entry = { id: 1, run_status: 'running', summary_json: JSON.stringify({ selection: rejected }) }
  s.resetLiveState(1)
  s.liveState.selection = { status: 'accepted', requested: 'A' }
  expect(s.selectionLabel(s.runSelection(entry))).toBe(t('agents.modelAccepted', { model: 'A' }))
  entry.run_status = 'completed'
  const label = s.selectionLabel(s.runSelection(entry))
  expect(label).toContain(t('agents.modelRejected', { model: 'A' }))
  expect(label).toContain(t('agents.modelReported', { model: 'B' }))
  expect(label).toContain(t('agents.effortRejected', { effort: 'high' }))
  s.resetLiveState(2)
  expect(s.liveState.selection).toBeUndefined()
})
