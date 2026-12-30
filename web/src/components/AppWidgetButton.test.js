import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { h } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { MyAppShell, MyHeaderPortal, MyWindowModal } from '@mingyue-ui/vue'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { usePortalStore } from '@/stores/portal'
import { useWidgetStore } from '@/stores/widgets'
import AppWidgetButton from './AppWidgetButton.vue'

enableAutoUnmount(afterEach)
beforeEach(() => {
  localStorage.clear()
  setActivePinia(createPinia())
  useSessionStore().authenticated = true
  useSessionStore().user = { id: 4, created_at: 'owner' }
})
afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

async function render({ modal = false, mobile = false, handoff, target = '/docs' } = {}) {
  const kind = handoff ? 'terminal' : 'files'
  const path = '/apps/' + kind
  vi.stubGlobal('matchMedia', () => Object.assign(new EventTarget(), { matches: mobile }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:pathMatch(.*)*', component: {} }] })
  const portal = usePortalStore()
  portal.isMobile = mobile
  if (modal) portal.openModalApp(path)
  await router.push(modal ? '/system/features' : path)
  mount(modal ? MyWindowModal : MyAppShell, {
    attachTo: document.body,
    props: { title: kind, ...(modal && { open: true }) },
    global: { plugins: [router], provide: { inAppModal: modal } },
    slots: { default: () => h(MyHeaderPortal, {}, () => h(AppWidgetButton, { kind, target, handoff })) },
  })
  await flushPromises()
  const header = document.querySelector('#my-app-header-extra-' + (modal ? 'modal' : 'page'))
  const button = header.querySelector('button[aria-label="' + t('widget.moveToWindow') + '"]')
  expect(button).toBeTruthy()
  return { portal, router, button, widgets: useWidgetStore() }
}

it('uses the modal action group, reuses the existing files widget and leaves the underlying page alone', async () => {
  const { widgets, button, portal, router } = await render({ modal: true })
  widgets.add('files', '/old')
  widgets.fold('files')
  button.click()
  expect(widgets.get('files')).toMatchObject({ target: '/docs', collapsed: false })
  expect(widgets.items).toHaveLength(1)
  expect(portal.activeModalAppPath).toBeNull()
  expect(router.currentRoute.value.path).toBe('/system/features')
})

it.each([true, false])('moves the full page to a widget before returning home (mobile=%s)', async mobile => {
  const { widgets, button, router } = await render({ mobile })
  button.click()
  expect(widgets.get('files').target).toBe('/docs')
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/')
})

it('never closes another app or hands a prior account’s directory to a widget', async () => {
  const { widgets, button, portal } = await render({ modal: true })
  portal.openModalApp('/apps/terminal')
  button.click()
  expect(portal.activeModalAppPath).toBe('/apps/terminal')
  portal.openModalApp('/apps/files')
  useSessionStore().user = { id: 8, created_at: 'other' }
  button.click()
  expect(portal.activeModalAppPath).toBe('/apps/files')
  expect(widgets.items).toHaveLength(0)
})

it('leaves the page open if the target cannot be registered', async () => {
  const { button, router, widgets } = await render({ target: 'invalid' })
  button.click()
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/apps/files')
  expect(widgets.items).toHaveLength(0)
})

it('closes the terminal only after a successful handoff, once per click burst', async () => {
  const handoff = vi.fn().mockReturnValueOnce(false).mockImplementation(target => {
    useWidgetStore().add('terminal', target)
    return true
  })
  const { button, router } = await render({ handoff, target: 'term-' + 'a'.repeat(32) })
  button.click()
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/apps/terminal')
  button.click()
  button.click()
  await flushPromises()
  expect(handoff).toHaveBeenCalledTimes(2)
  expect(router.currentRoute.value.path).toBe('/')
})
