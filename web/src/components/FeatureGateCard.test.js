import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import FeatureGateCard from './FeatureGateCard.vue'

afterEach(() => vi.restoreAllMocks())

it('keeps the command and probe results in the card footer when the feature changes state', async () => {
  const feature = {
    id: 'docker',
    enabled: false,
    deps_satisfied: false,
    missing_bins: ['docker-cli'],
    enable_command: 'enable docker',
    disable_command: 'disable docker',
  }
  const wrapper = mount(FeatureGateCard, { props: { feature }, global: { plugins: [createPinia()] } })
  const card = wrapper.get('article.my-card')
  expect(card.get('.my-card-body .my-subpanel').text()).toContain('docker-cli')
  expect(card.get('.my-badge').attributes('data-tone')).toBe('neutral')
  const footer = card.get('.my-card-foot')
  expect(footer.get('code').text()).toBe(feature.enable_command)
  await wrapper.setProps({ feature: { ...feature, enabled: true } })
  expect(card.get('.my-badge').attributes('data-tone')).toBe('success')
  expect(footer.get('code').text()).toBe(feature.disable_command)
  vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { ok: true, message: 'Probe OK' } })
  await footer.findAll('button').at(-1).trigger('click')
  await flushPromises()
  expect(footer.text()).toContain('Probe OK')
  expect(wrapper.emitted('probed')).toHaveLength(1)
  wrapper.unmount()
})
