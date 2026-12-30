import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MyNotificationBell } from '@mingyue-ui/vue'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import NotificationBell from './NotificationBell.vue'

vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => ({ path: '/' }),
  useRouter: () => ({ push: vi.fn() }),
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

describe('NotificationBell', () => {
  beforeEach(() => {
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
