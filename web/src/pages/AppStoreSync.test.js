import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import { gate } from './pageTestHarness'
import AppStore from './AppStorePage.vue'

const apps = '/api/v1/appstore/apps'
const sources = '/api/v1/appstore/sources'
const sync = '/api/v1/appstore/sync'
const official = { id: 'official', name: 'MingYue', enabled: true, syncing: false, app_count: 10, catalog_version: 'v1' }
const community = { id: 'community', name: 'CasaOS', enabled: true, syncing: true, app_count: 0 }
const empty = { ...official, syncing: true, app_count: 0, catalog_version: undefined }
const updated = { ...official, catalog_version: 'v2' }
const status = (...list) => ({ data: { sources: list, syncing: list.some(s => s.syncing) } })
function catalog(list, due = false, title = 'Original') {
  const items = list.flatMap(s => Array.from({ length: s.app_count }, (_, i) => ({
    id: s.id + i, source_id: s.id, source_name: s.name, title: title + i, slug: 'demo', category: 'media',
  })))
  return { data: { ...status(...list).data, refresh_due: due, items, total: items.length, categories: ['media'] } }
}

beforeEach(() => vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] }))
afterEach(() => vi.useRealTimers())

async function open(initial, response) {
  const list = vi.fn().mockResolvedValue(initial)
  const poll = vi.fn()
  const get = vi.spyOn(apiClient, 'GET').mockImplementation(async (path, options) => {
    if (path === apps) return list(options.params.query)
    if (path === sources) return poll()
    if (path === '/api/v1/portal/home') return { data: { settings: {}, apps: [] } }
    return { data: null }
  })
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValue(response)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:pathMatch(.*)*', component: {} }] })
  await router.push('/apps/store')
  const w = mount(AppStore, {
    shallow: true,
    global: {
      plugins: [createPinia(), router],
      stubs: { MyCard: false, MyAlert: false, MyEmptyState: false, MyButton: false, MyChipGroup: false, MyChip: false },
    },
  })
  await flushPromises()
  return { w, s: w.vm.$.setupState, list, poll, post, get }
}

async function tick() {
  await vi.advanceTimersByTimeAsync(2000)
  await flushPromises()
}

it('shows the first 10 official apps while CasaOS is pending and keeps them on failure', async () => {
  const initial = [{ ...empty, syncing: false }, { ...community, syncing: false }]
  const { s, w, list, post, poll } = await open(catalog(initial, true), status(empty, community))
  expect(post).toHaveBeenCalledWith(sync, { body: { only_if_stale: true } })
  expect(w.find('app-loading-state-stub').exists()).toBe(true)
  expect(w.text()).not.toContain(t('store.noMatch'))
  expect(w.text()).not.toContain(t('store.emptyHint'))
  list.mockResolvedValue(catalog([official, community]))
  poll.mockResolvedValueOnce(status(official, community))
  await tick()
  expect(s.syncing).toBe(true)
  expect(s.allSourcesCount).toBe(10)
  expect(w.findAll('article')).toHaveLength(10)
  expect(w.text()).not.toContain(t('store.updated'))
  poll.mockResolvedValueOnce(status(official, { ...community, syncing: false, last_error: 'offline' }))
  await tick()
  expect(s.syncing).toBe(false)
  expect(w.findAll('article')).toHaveLength(10)
  expect(w.get('.my-alert').text()).toContain('CasaOS')
  expect(w.text()).not.toContain(t('store.noMatch'))
  await tick()
  expect(poll).toHaveBeenCalledTimes(2)
})

it('retains the cached view on a same-count change until Reload, preserving filters', async () => {
  const { s, w, list, poll } = await open(catalog([official], true), status({ ...official, syncing: true }))
  s.searchQuery = 'demo'
  s.sourceFilter = official.id
  s.activeCategory = 'media'
  poll.mockResolvedValue(status(updated))
  await tick()
  expect(w.text()).toContain('Original0')
  expect(list).toHaveBeenCalledTimes(1)
  expect(w.get('.my-alert').text()).toContain(t('store.updated'))
  list.mockResolvedValue(catalog([updated], false, 'New'))
  await w.get('.my-alert button').trigger('click')
  await flushPromises()
  expect(list).toHaveBeenLastCalledWith(expect.objectContaining({ q: 'demo', source_id: 'official', category: 'media' }))
  expect(w.text()).toContain('New0')
  expect(w.find('.my-alert').exists()).toBe(false)
})

it('does not notify or re-fetch unchanged content even if its refresh time advanced', async () => {
  const { w, list, s, post } = await open(catalog([official], true), status({ ...official, last_synced_at: 'later' }))
  expect(post).toHaveBeenCalledTimes(1)
  expect(w.find('.my-alert').exists()).toBe(false)
  expect(s.syncing).toBe(false)
  expect(list).toHaveBeenCalledTimes(1)
})

it('skips fresh sources, but explicit refresh still updates the grid immediately', async () => {
  const { s, w, post, list } = await open(catalog([official]), status(updated))
  expect(post).not.toHaveBeenCalled()
  list.mockResolvedValue(catalog([updated], false, 'Manual'))
  await s.syncAllSources()
  expect(post).toHaveBeenCalledWith(sync, { body: {} })
  expect(w.text()).toContain('Manual0')
  expect(w.text()).not.toContain(t('store.updated'))
})

it('joins an ongoing sync, avoids overlapping polls and ignores results after close', async () => {
  const pending = gate()
  const { w, s, post, poll, list } = await open(catalog([{ ...official, syncing: true }]))
  const toast = vi.spyOn(useToastStore(), 'success')
  poll.mockReturnValue(pending.promise)
  await tick()
  await tick()
  expect(post).not.toHaveBeenCalled()
  expect(poll).toHaveBeenCalledTimes(1)
  w.unmount()
  pending.resolve(status(updated))
  await tick()
  expect(toast).not.toHaveBeenCalled()
  expect(s.updateAvailable).toBe(false)
  expect(list).toHaveBeenCalledTimes(1)
  expect(poll).toHaveBeenCalledTimes(1)
  const next = await open(catalog([updated], false, 'Fresh'))
  expect(next.w.text()).toContain('Fresh0')
  expect(next.w.find('.my-alert').exists()).toBe(false)
  expect(next.post).not.toHaveBeenCalled()
})

it('ignores a late empty response from a previous search and retries catalog failures', async () => {
  const { s, w, list } = await open(catalog([official]))
  const pending = gate()
  list.mockReturnValueOnce(pending.promise).mockRejectedValueOnce(new Error('offline'))
  const stale = s.loadApps()
  s.selectSource('official')
  await flushPromises()
  expect(w.get('.my-alert').text()).toContain(t('store.loadFailed'))
  list.mockResolvedValueOnce(catalog([updated], false, 'New'))
  await w.get('.my-alert button').trigger('click')
  await flushPromises()
  pending.resolve(catalog([]))
  await stale
  expect(w.text()).toContain('New0')
  expect(w.find('.my-alert').exists()).toBe(false)
})

it('fills a selected uncached source even if another source already has cached apps', async () => {
  const { s, w, list, poll } = await open(catalog([official, community]))
  list.mockResolvedValueOnce({ data: { ...catalog([official, community]).data, items: [], total: 0 } })
  s.selectSource('community')
  await flushPromises()
  expect(w.find('app-loading-state-stub').exists()).toBe(true)
  expect(w.text()).not.toContain(t('store.noMatch'))
  const ready = { ...community, app_count: 1, syncing: false, catalog_version: 'ready' }
  const result = catalog([ready], false, 'Community')
  result.data.sources = [official, ready]
  list.mockResolvedValue(result)
  poll.mockResolvedValue(status(official, ready))
  await tick()
  expect(w.text()).toContain('Community0')
  expect(w.find('.my-alert').exists()).toBe(false)
})

it('clears the update notice after a slow reload despite repeated reports of the same version', async () => {
  const { w, poll, list } = await open(catalog([official, community]))
  poll.mockResolvedValue(status(updated, community))
  await tick()
  const pending = gate()
  list.mockReturnValueOnce(pending.promise)
  await w.get('.my-alert button').trigger('click')
  await tick()
  pending.resolve(catalog([updated, community], false, 'Latest'))
  await flushPromises()
  expect(w.text()).toContain('Latest0')
  expect(w.find('.my-alert').exists()).toBe(false)
})

it('recovers from a transient status failure and bounds retries when offline', async () => {
  const { s, w, poll } = await open(catalog([official, community]))
  poll.mockRejectedValue(new Error('offline')).mockRejectedValueOnce(new Error('temporary')).mockResolvedValueOnce(status(official, community))
  await tick()
  await tick()
  expect(s.syncing).toBe(true)
  expect(w.find('.my-alert').exists()).toBe(false)
  for (let i = 0; i < 4; i++) await tick()
  expect(s.syncing).toBe(false)
  expect(poll).toHaveBeenCalledTimes(5)
  expect(w.get('.my-alert').text()).toContain(t('store.syncFailed'))
  expect(w.findAll('article')).toHaveLength(10)
})
