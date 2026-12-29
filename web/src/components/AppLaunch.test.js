import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineAsyncComponent, h, nextTick, ref } from 'vue'
import { createMemoryHistory, createRouter, isNavigationFailure, NavigationFailureType, RouterView } from 'vue-router'
import { afterEach, expect, it, vi } from 'vitest'
import { onAppLaunch } from '@/composables/useAppLaunch'
import { t } from '@/i18n'
import { trackNavigation } from '@/router/navigation'
import AppLaunch from './AppLaunch.vue'

enableAutoUnmount(afterEach)
function deferred() {
  let resolve
  const promise = new Promise(done => { resolve = done })
  return { promise, resolve }
}
function page(load) {
  return { setup() { onAppLaunch(load); return () => h('div', 'ready') } }
}

it('retains one animated status from the window chunk through the first response', async () => {
  const chunk = deferred()
  const api = deferred()
  const app = defineAsyncComponent(() => chunk.promise)
  const w = mount(AppLaunch, { props: { path: '/apps/docker' }, slots: { default: () => h(app) } })
  await nextTick()
  const spinner = w.get('[role=status] .my-spinner').element
  chunk.resolve(page(() => api.promise))
  await flushPromises()
  expect(w.findAll('[role=status]')).toHaveLength(1)
  expect(w.get('.my-spinner').element).toBe(spinner)
  expect(w.get('[role=status]').text()).toBe(t('window.loading', { title: t('app.docker.title') }))
  api.resolve()
  await flushPromises()
  expect(w.find('[role=status]').exists()).toBe(false)
  expect(w.text()).toBe('ready')
})

it('ignores an old response, and supports retry after the current launch fails', async () => {
  const old = deferred()
  const current = deferred()
  const load = vi.fn().mockImplementationOnce(async () => { await current.promise; throw Error('offline') }).mockResolvedValue(undefined)
  const first = page(() => old.promise)
  const second = page(load)
  const switched = ref(false)
  const w = mount(AppLaunch, {
    props: { page: true, path: '/apps/files' }, slots: { default: () => h(switched.value ? second : first) },
    global: { stubs: { teleport: true } },
  })
  switched.value = true
  await w.setProps({ path: '/apps/agents' })
  old.resolve()
  await flushPromises()
  expect(w.get('[role=status]').text()).toContain(t('app.agents.title'))
  current.resolve()
  await flushPromises()
  await w.get('[role=alert] button').trigger('click')
  await flushPromises()
  expect(load).toHaveBeenCalledTimes(2)
  expect(w.find('.app-launch-status').exists()).toBe(false)
})

it('offers retry instead of showing an unlock prompt when a status endpoint is unavailable', async () => {
  const load = vi.fn().mockResolvedValueOnce(false).mockResolvedValueOnce(true)
  const app = page(load)
  const w = mount(AppLaunch, { props: { path: '/apps/agents' }, slots: { default: () => h(app) } })
  await flushPromises()
  expect(w.find('[role=status]').exists()).toBe(false)
  expect(w.find('.app-launch-pending').exists()).toBe(true)
  expect(w.find('[aria-busy=true]').exists()).toBe(false)
  await w.get('[role=alert] button').trigger('click')
  await flushPromises()
  expect(w.find('.app-launch-pending').exists()).toBe(false)
  expect(w.find('.app-launch-status').exists()).toBe(false)
})

it('clears a failed dynamic import when retry loads the window module', async () => {
  const load = vi.fn().mockRejectedValueOnce(Error('offline')).mockResolvedValueOnce(page(async () => {}))
  const app = defineAsyncComponent(load)
  const w = mount(AppLaunch, { props: { path: '/apps/terminal' }, slots: { default: () => h(app) } })
  await flushPromises()
  await w.get('[role=alert] button').trigger('click')
  await flushPromises()
  expect(load).toHaveBeenCalledTimes(2)
  expect(w.find('.app-launch-status').exists()).toBe(false)
  expect(w.text()).toBe('ready')
})

it('announces full-page navigation before the lazy chunk and hands off to the app without restarting', async () => {
  const chunk = deferred()
  const api = deferred()
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', component: { render: () => null } },
    { path: '/apps/files', component: () => chunk.promise },
  ] })
  const { pending } = trackNavigation(router)
  await router.push('/')
  mount({ render: () => h(AppLaunch, {
    page: true, path: router.currentRoute.value.path, destination: pending.value?.path,
  }, () => h(RouterView)) }, { global: { plugins: [router] } })
  const open = router.push('/apps/files')
  await flushPromises()
  const spinner = document.querySelector('.app-launch-status .my-spinner')
  expect(spinner).toBeTruthy()
  expect(document.querySelector('[role=status]').textContent).toContain(t('app.files.title'))
  chunk.resolve(page(() => api.promise))
  await open
  await flushPromises()
  expect(document.querySelector('.app-launch-status .my-spinner')).toBe(spinner)
  api.resolve()
  await flushPromises()
  expect(document.querySelector('.app-launch-status')).toBeNull()
})

it('handles racing routes, failed imports, retries and query-only navigation', async () => {
  const first = deferred()
  const second = deferred()
  const component = { render: () => null }
  const broken = vi.fn().mockRejectedValueOnce(Error('offline')).mockResolvedValue(component)
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', component },
    { path: '/apps/files', component: () => first.promise },
    { path: '/system/features', component: () => second.promise },
    { path: '/apps/docker', component: broken },
  ] })
  const { pending, failed } = trackNavigation(router)
  await router.push('/')
  const a = router.push('/apps/files')
  await flushPromises()
  const b = router.push('/system/features')
  await flushPromises()
  first.resolve(component)
  await a
  expect(pending.value.path).toBe('/system/features')
  second.resolve(component)
  await b
  const failedDownload = await router.push('/apps/docker')
  expect(isNavigationFailure(failedDownload, NavigationFailureType.aborted)).toBe(true)
  expect(router.currentRoute.value.path).toBe('/system/features')
  expect(pending.value).toBeUndefined()
  expect(failed.value.path).toBe('/apps/docker')
  await router.push(failed.value.fullPath)
  expect(failed.value).toBeUndefined()
  const query = deferred()
  router.beforeEach(() => query.promise)
  const samePage = router.push('/apps/docker?tab=images')
  await flushPromises()
  expect(pending.value).toBeUndefined()
  query.resolve()
  await samePage
})

it('provides feedback during session checks without downloading a protected destination before a redirect', async () => {
  const check = deferred()
  const load = vi.fn().mockResolvedValue({ render: () => null })
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/login', component: { render: () => null } },
    { path: '/apps/agents', component: load },
  ] })
  const { pending } = trackNavigation(router, to => to.path === '/login' ? true : check.promise)
  const open = router.push('/apps/agents')
  await flushPromises()
  expect(pending.value.path).toBe('/apps/agents')
  expect(load).not.toHaveBeenCalled()
  check.resolve('/login')
  await open
  expect(load).not.toHaveBeenCalled()
  expect(pending.value).toBeUndefined()
  expect(router.currentRoute.value.path).toBe('/login')
})
