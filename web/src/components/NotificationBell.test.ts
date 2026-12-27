import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import NotificationBell from './NotificationBell.vue'

vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/' }),
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    GET: vi.fn().mockResolvedValue({ data: { items: [], unread_count: 0 } }),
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
