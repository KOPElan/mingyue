import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MyNotificationBell } from '@mingyue-ui/vue'
import { currentLocale, t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import NotificationBell from './NotificationBell.vue'

const push = vi.hoisted(() => vi.fn())
vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => ({ path: '/' }),
  useRouter: () => ({ push }),
}))

const get = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({
  apiClient: {
    GET: get.mockResolvedValue({ data: { items: [], unread_count: 0 } }),
    POST: vi.fn().mockResolvedValue({ data: {} }),
    DELETE: vi.fn().mockResolvedValue({ data: {} }),
  },
  extractApiError: (e: unknown) => String(e),
}))

const storeJob = {
  category: 'jobs', source: 'store.sync', link: '/apps/store', level: 'error',
  title: 'server title', message: 'server text', created_at: '2026-01-01T10:00:00Z', read: true,
}
const cliJob = { ...storeJob, source: 'cli.install', link: '/system/agents' }

describe('NotificationBell', () => {
  beforeEach(() => {
    push.mockClear()
    setActivePinia(createPinia())
    document.body.innerHTML = ''
  })

  it('localizes Anydrop messages and only navigates to valid internal records', async () => {
    const item = {
      id: 1, title: 'Anydrop', message: 'server text', created_at: '2026-01-01T10:00:00Z',
      source: 'anydrop', level: 'info', read: true, link: '/apps/anydrop?topic=3&message=9',
    }
    get.mockResolvedValueOnce({
      data: { items: [item, { ...item, id: 2, link: '//example.com' }] },
      response: new Response(),
    })
    const wrapper = mount(NotificationBell)
    await flushPromises()
    const bell = wrapper.getComponent(MyNotificationBell)
    const items = bell.props('items')
    expect(items[0]).toMatchObject({ message: t('notify.anydropMessage'), clickable: true })
    expect(items[1]?.clickable).toBe(false)
    const portal = usePortalStore()
    bell.vm.$emit('select', items[1]!)
    expect(portal.activeModalAppPath).toBeNull()
    bell.vm.$emit('select', items[0]!)
    expect(portal.activeModalAppPath).toBe('/apps/anydrop')
    expect(portal.modalAppQuery).toEqual({ topic: '3', message: '9' })
    wrapper.unmount()
  })

  it('localizes failed and interrupted jobs and opens their own app or settings page', async () => {
    get.mockResolvedValueOnce({ data: { items: [
      { ...storeJob, id: 1 }, { ...cliJob, id: 2 },
      { ...storeJob, id: 3, level: 'warning' }, { ...cliJob, id: 4, level: 'warning' },
    ] } })
    const original = currentLocale.value
    const wrapper = mount(NotificationBell)
    await flushPromises()
    const bell = wrapper.getComponent(MyNotificationBell)
    try {
      for (const locale of ['en-US', 'zh-CN', 'zh-TW'] as const) {
        currentLocale.value = locale
        await wrapper.vm.$nextTick()
        expect(bell.props('items')).toMatchObject([
          { title: t('jobs.storeFailed'), message: t('jobs.failureHint'), level: 'danger', clickable: true },
          { title: t('jobs.cliFailed'), message: t('jobs.failureHint'), level: 'danger', clickable: true },
          { title: t('jobs.storeInterrupted'), message: t('jobs.interruptHint'), level: 'warning', clickable: true },
          { title: t('jobs.cliInterrupted'), message: t('jobs.interruptHint'), level: 'warning', clickable: true },
        ])
      }
      const portal = usePortalStore()
      const items = bell.props('items')
      bell.vm.$emit('select', items[0]!)
      expect(portal.activeModalAppPath).toBe('/apps/store')
      expect(push).not.toHaveBeenCalled()
      bell.vm.$emit('select', items[3]!)
      expect(portal.activeModalAppPath).toBeNull()
      expect(push).toHaveBeenCalledWith('/system/agents')

      portal.isMobile = true
      bell.vm.$emit('select', items[2]!)
      expect(push).toHaveBeenLastCalledWith({ path: '/apps/store', query: {}, force: true })
    } finally {
      currentLocale.value = original
      wrapper.unmount()
    }
  })

  it('rejects mismatched, missing or modified job destinations even on direct selection', async () => {
    const invalid = [
      { ...storeJob, link: '/apps/agents?task=1' },
      { ...storeJob, link: ' /apps/store' },
      { ...storeJob, link: '/apps/store?' },
      { ...storeJob, category: 'system' },
      { ...storeJob, source: 'other' },
      { ...storeJob, level: 'success' },
      { ...cliJob, link: '/apps/store' },
      { ...cliJob, link: '/system/agents?next=/apps/terminal' },
      { ...cliJob, link: '/system/agents#section' },
      { ...cliJob, link: '//example.com/system/agents' },
      { ...cliJob, link: '' },
      { ...cliJob, source: 'agents' },
    ]
    get.mockResolvedValueOnce({ data: { items: invalid.map((item, id) => ({ ...item, id: id + 1 })) } })
    const wrapper = mount(NotificationBell)
    await flushPromises()
    const bell = wrapper.getComponent(MyNotificationBell)
    const portal = usePortalStore()
    portal.openModalApp('/apps/files')
    const items = bell.props('items')
    expect(items).toHaveLength(invalid.length)
    for (const item of items) {
      expect(item.clickable).toBe(false)
      bell.vm.$emit('select', item)
      expect(portal.activeModalAppPath).toBe('/apps/files')
    }
    expect(push).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('uses ghost trigger when variant="glass" and opens fixed teleported my-glass-popover panel on click', async () => {
    const wrapper = mount(NotificationBell, {
      props: { variant: 'glass' },
      global: {
        stubs: {
          teleport: false,
        },
      },
      attachTo: document.body,
    })

    const trigger = wrapper.find('button')
    expect(trigger.attributes('data-variant')).toBe('ghost')

    expect(document.body.querySelector('.my-glass-popover')).toBeNull()
    await trigger.trigger('click')
    const panel = document.body.querySelector('.my-glass-popover') as HTMLElement | null
    expect(panel).not.toBeNull()
    expect(panel?.style.position).toBe('fixed')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(document.body.querySelector('.my-glass-popover')).toBeNull()

    wrapper.unmount()
  })
})
