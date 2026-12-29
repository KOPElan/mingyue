import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, expect, it, vi } from 'vitest'
import { Box } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { copyToClipboard } from '@/utils/clipboard'
import AppFeatureGate from './AppFeatureGate.vue'
import FeatureGateCard from './FeatureGateCard.vue'

vi.mock('@/utils/clipboard', () => ({ copyToClipboard: vi.fn(async () => true) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

const feature = {
  id: 'docker', title: 'Docker', enabled: false,
  enable_command: 'sudo mingyue feature enable docker',
  disable_command: 'sudo mingyue feature disable docker',
  missing_bins: ['docker'], install_pkgs: ['docker.io'],
}

it('keeps the unlock command visible, with optional diagnostics and one refresh per request', async () => {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:path(.*)', component: {} }] })
  await router.push('/')
  const refresh = vi.fn(async () => {})
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { ok: true, message: 'Connected' } })
  const w = mount(AppFeatureGate, { props: { icon: Box, feature, refresh }, global: { plugins: [createPinia(), router] } })
  const button = key => w.findAll('button').find(b => b.text() === t(key))
  expect(w.get('h2').text()).toContain(t('feat.docker.title'))
  expect(w.get('details').element.open).toBe(false)
  expect(w.get('code').text()).toBe(feature.enable_command)
  await button('common.copy').trigger('click')
  expect(copyToClipboard).toHaveBeenCalledWith(feature.enable_command)
  expect(post).not.toHaveBeenCalled()
  await w.get('summary').trigger('click')
  expect(w.get('details').text()).toContain('docker.io')
  await button('gate.probe').trigger('click')
  await flushPromises()
  expect(w.text()).toContain('Connected')
  expect(refresh).toHaveBeenCalledTimes(1)
  await button('common.refresh').trigger('click')
  expect(refresh).toHaveBeenCalledTimes(2)
  await button('layout.navFeatures').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/system/features')
})

it('keeps the system center diagnostics and the correct disable command for enabled features', () => {
  const w = mount(FeatureGateCard, { props: { feature: { ...feature, enabled: true } }, global: { plugins: [createPinia()] } })
  expect(w.text()).toContain(feature.disable_command)
  expect(w.text()).toContain(t('gate.probe'))
  expect(w.find('details').exists()).toBe(false)
})
