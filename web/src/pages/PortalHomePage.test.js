import { flushPromises } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import { currentLocale, LOCALE_OPTIONS, t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore } from '@/stores/widgets'
import { isPortalCardType, widgetCatalog } from '@/widgets/portalCards'
import PortalHomePage from './PortalHomePage.vue'
import AllAppsPage from './AllAppsPage.vue'
import { setup } from './pageTestHarness'

beforeEach(() => {
  localStorage.clear()
  useSessionStore().user = { id: 7, created_at: 'now' }
})

async function home() {
  const portal = usePortalStore()
  portal.settings.widgets = [{ id: 'first', type: 'cpu_load', span: 2 }]
  const update = vi.spyOn(portal, 'updateWidgets').mockImplementation(async next => {
    portal.settings.widgets = next
  })
  const { w, s } = await setup(PortalHomePage, {
    MyButton: false,
    AddWidgetButton: false,
    MyModal: { props: ['open'], template: '<div v-if="open" role="dialog"><slot /></div>' },
  })
  return { w, s, portal, update, floating: useWidgetStore() }
}

it.each([
  ['.home-app-icon-motion', PortalHomePage],
  ['.lp-squircle-wrap', AllAppsPage],
])('keeps badges and status dots inside the moving icon wrapper %s', async (motion, page) => {
  const portal = usePortalStore()
  portal.apps = [
    { id: 1, title: 'Anydrop', url: '/apps/anydrop' },
    { id: 2, title: 'Photos', url: '/photos', compose_stack: 'photos' },
  ]
  vi.spyOn(portal, 'getAppStackState').mockImplementation(app => app.compose_stack ? 'running' : null)
  const { w, get, s } = await setup(page, { AppIcon: false })
  const telemetry = useTelemetryStore()
  get.mockResolvedValueOnce({ data: { items: Array.from({ length: 100 }, (_, id) => ({ id, source: 'anydrop' })) } })
  await telemetry.fetchNotifications()
  await flushPromises()
  const badges = w.findAll(motion + ' > .app-icon-tile + span')
  expect(badges).toHaveLength(2)
  expect(badges.map(b => b.text())).toContain('99+')
  expect(badges.map(b => b.attributes('title'))).toContain('运行中')
  if (page === PortalHomePage) portal.customizeMode = true
  else s.editMode = true
  await flushPromises()
  expect(w.find(motion + ' > .app-icon-tile + span').exists()).toBe(false)
})

it.each(LOCALE_OPTIONS)('distinguishes all card actions in $id', ({ id }) => {
  const previous = currentLocale.value
  try {
    currentLocale.value = id
    expect(new Set(widgetCatalog.map(item => t(item.titleKey))).size).toBe(widgetCatalog.length)
  } finally {
    currentLocale.value = previous
  }
})

it('offers a separate floating action for every standard and compact preview', async () => {
  const { w, s, portal, update, floating } = await home()
  portal.customizeMode = true
  const initial = [...portal.settings.widgets]
  expect(new Set(widgetCatalog.map(item => item.type)).size).toBe(23)
  expect(isPortalCardType('unknown')).toBe(false)
  for (const item of widgetCatalog) {
    expect(isPortalCardType(item.type)).toBe(true)
    s.widgetModalOpen = true
    await flushPromises()
    const picker = w.get('[role="dialog"]')
    expect(picker.find('button button').exists()).toBe(false)
    const label = t('widget.add') + ' · ' + t(item.titleKey)
    await picker.get('button[aria-label="' + label + '"]').trigger('click')
    expect(floating.get(item.type)?.collapsed).toBe(false)
    expect(w.find('[role="dialog"]').exists()).toBe(false)
  }
  expect(update).not.toHaveBeenCalled()
  expect(portal.settings.widgets).toEqual(initial)
})

it('adds a preview to the grid without opening a floating widget', async () => {
  const { w, s, update, floating } = await home()
  s.widgetModalOpen = true
  await flushPromises()
  const label = t('home.widgetClickAdd') + ' · ' + t('widget.mem_mini.title')
  await w.get('button[aria-label="' + label + '"]').trigger('click')
  await flushPromises()
  expect(update).toHaveBeenCalledWith([
    { id: 'first', type: 'cpu_load', span: 2 },
    expect.objectContaining({ type: 'mem_mini', span: 1 }),
  ])
  expect(floating.get('mem_mini')).toBeUndefined()
  expect(s.widgetModalOpen).toBe(false)
})

it.each([true, false])('keeps a grid card independent from its floating widget (mobile %s)', async mobile => {
  const { w, portal, update, floating } = await home()
  portal.isMobile = mobile
  await flushPromises()
  expect(w.find('.widget-actions').exists()).toBe(false)
  expect(w.findComponent({ name: 'AddWidgetButton' }).exists()).toBe(false)
  portal.customizeMode = true
  await flushPromises()
  await w.get('.widget-actions button').trigger('click')
  expect(floating.get('cpu_load')).toBeDefined()
  expect(update).not.toHaveBeenCalled()

  floating.fold('cpu_load')
  portal.customizeMode = false
  await flushPromises()
  expect(w.find('.widget-actions').exists()).toBe(false)
  expect(floating.get('cpu_load')?.collapsed).toBe(true)
  portal.customizeMode = true
  await flushPromises()
  expect(w.get('.home-widget-card').attributes('draggable')).toBe(String(!mobile))
  await w.get('.widget-actions button').trigger('click')
  expect(floating.get('cpu_load')?.collapsed).toBe(false)
  expect(update).not.toHaveBeenCalled()
  await w.get('.widget-actions button[aria-label="' + t('common.delete') + '"]').trigger('click')
  expect(update).toHaveBeenCalledWith([])
  expect(floating.get('cpu_load')).toBeDefined()
})
