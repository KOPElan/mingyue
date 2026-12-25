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

  it('uses liquid-glass trigger when variant="glass" and opens fixed teleported panel on click', async () => {
    const wrapper = mount(NotificationBell, {
      props: { variant: 'glass' },
      global: {
        directives: {
          'liquid-glass': {},
        },
        stubs: {
          teleport: false,
        },
      },
      attachTo: document.body,
    })

    const trigger = wrapper.find('button')
    expect(trigger.classes()).toContain('liquid-glass')
    expect(trigger.classes()).toContain('liquid-btn')

    expect(document.body.querySelector('.liquid-glass-popover')).toBeNull()
    await trigger.trigger('click')
    const panel = document.body.querySelector('.liquid-glass-popover')
    expect(panel).not.toBeNull()
    expect(panel?.classList.contains('fixed')).toBe(true)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(document.body.querySelector('.liquid-glass-popover')).toBeNull()

    wrapper.unmount()
  })
})
